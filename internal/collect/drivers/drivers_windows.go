//go:build windows

package drivers

import (
	"context"
	"strconv"
	"strings"

	"github.com/maxb1906/releve/internal/collect"
	"github.com/maxb1906/releve/internal/snapshot"
	"github.com/maxb1906/releve/internal/winutil"
)

type drv struct {
	class, name, version, date, provider, signed, signer, inf, manufacturer, hwid string
	count                                                                         int
}

func (Collector) Collect(ctx context.Context, _ *collect.Options) ([]collect.Entity, []collect.Warning) {
	var warns []collect.Warning
	props := []string{"DeviceName", "DeviceClass", "DriverVersion", "DriverDate", "DriverProviderName", "IsSigned", "Signer", "InfName", "Manufacturer", "HardWareID"}
	rows, err := winutil.WMIQuery(ctx, `root\cimv2`, "SELECT "+strings.Join(props, ",")+" FROM Win32_PnPSignedDriver", props)
	var list []drv
	if err != nil || len(rows) == 0 {
		if err != nil {
			warns = append(warns, collect.Warning{Level: "warn", Message: "Win32_PnPSignedDriver indisponible, repli sur le registre (sans signature) : " + err.Error()})
		}
		list = fromRegistry()
	} else {
		for _, r := range rows {
			if r["DeviceName"] == "" && r["InfName"] == "" {
				continue
			}
			list = append(list, drv{class: r["DeviceClass"], name: r["DeviceName"], version: r["DriverVersion"], date: CIMDate(r["DriverDate"]),
				provider: r["DriverProviderName"], signed: r["IsSigned"], signer: r["Signer"], inf: r["InfName"], manufacturer: r["Manufacturer"], hwid: r["HardWareID"]})
		}
	}
	// Dédoublonnage : un même pilote sert souvent plusieurs instances de périphérique.
	merged := map[string]*drv{}
	var order []string
	for i := range list {
		d := list[i]
		id := strings.ToLower(d.class + "|" + d.name + "|" + d.provider + "|" + d.version)
		if m, ok := merged[id]; ok {
			m.count++
			continue
		}
		d.count = 1
		merged[id] = &d
		order = append(order, id)
	}
	var out []collect.Entity
	for _, id := range order {
		d := merged[id]
		attrs := map[string]string{"class": d.class, "date": d.date, "inf": d.inf, "manufacturer": d.manufacturer, "signer": d.signer, "hardware_id": d.hwid}
		if d.signed != "" {
			attrs["signed"] = d.signed
		}
		if d.count > 1 {
			attrs["instances"] = strconv.Itoa(d.count)
		}
		for k, v := range attrs {
			if v == "" {
				delete(attrs, k)
			}
		}
		out = append(out, collect.Entity{
			Key:      snapshot.MakeKey(snapshot.CatDriver, d.class, d.name, d.provider, d.version),
			Category: snapshot.CatDriver, Kind: strings.ToLower(firstNonEmpty(d.class, "autre")), Name: d.name,
			Version: d.version, Publisher: d.provider, Attrs: attrs,
		})
	}
	return out, warns
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if s != "" {
			return s
		}
	}
	return ""
}

func fromRegistry() []drv {
	var out []drv
	k, err := winutil.Open(winutil.HKLM, `SYSTEM\CurrentControlSet\Control\Class`, 0)
	if err != nil {
		return nil
	}
	defer k.Close()
	for _, guid := range k.SubKeys() {
		c, err := k.Sub(guid)
		if err != nil {
			continue
		}
		class := c.String("Class")
		for _, inst := range c.SubKeys() {
			if len(inst) != 4 {
				continue
			}
			s, err := c.Sub(inst)
			if err != nil {
				continue
			}
			if v := s.String("DriverVersion"); v != "" {
				out = append(out, drv{class: class, name: s.String("DriverDesc"), version: v, date: CIMDate(s.String("DriverDate")),
					provider: s.String("ProviderName"), inf: s.String("InfPath"), hwid: s.String("MatchingDeviceId")})
			}
			s.Close()
		}
		c.Close()
	}
	return out
}
