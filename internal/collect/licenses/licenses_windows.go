//go:build windows

package licenses

import (
	"context"
	"strings"

	"github.com/maxb1906/releve/internal/collect"
	"github.com/maxb1906/releve/internal/snapshot"
	"github.com/maxb1906/releve/internal/winutil"
)

func keyAttrs(attrs map[string]string, full string, opts *collect.Options) {
	if full == "" {
		return
	}
	if opts.IncludeKeys {
		attrs["key"] = full
		attrs["key_full"] = "true"
	} else {
		attrs["key"] = MaskKey(full)
	}
}

func (Collector) Collect(ctx context.Context, opts *collect.Options) ([]collect.Entity, []collect.Warning) {
	var out []collect.Entity
	var warns []collect.Warning
	add := func(kind, name, ver string, key []string, attrs map[string]string) {
		for k, v := range attrs {
			if strings.TrimSpace(v) == "" {
				delete(attrs, k)
			}
		}
		out = append(out, collect.Entity{
			Key: snapshot.MakeKey(append([]string{snapshot.CatLicense, kind}, key...)...), Category: snapshot.CatLicense,
			Kind: kind, Name: name, Version: ver, Attrs: attrs,
		})
	}

	// 1. Clé OEM en firmware (ACPI MSDM).
	if t, err := winutil.FirmwareTable("ACPI", "MSDM"); err == nil {
		if k := ParseMSDM(t); k != "" {
			attrs := map[string]string{"source": "ACPI MSDM"}
			keyAttrs(attrs, k, opts)
			add("windows-oem", "Clé OEM (firmware)", "", []string{"firmware"}, attrs)
		}
	}

	// 2. Windows installé (registre).
	winAttrs := map[string]string{}
	winName := "Windows"
	if k, err := winutil.Open(winutil.HKLM, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, 0); err == nil {
		winName = k.String("ProductName")
		winAttrs["edition"] = k.String("EditionID")
		winAttrs["product_id"] = k.String("ProductId")
		if id := k.Binary("DigitalProductId"); id != nil {
			if key := DecodeProductKey(id); key != "" {
				keyAttrs(winAttrs, key, opts)
			}
		}
		k.Close()
	}
	if k, err := winutil.Open(winutil.HKLM, `SOFTWARE\Microsoft\Windows NT\CurrentVersion\SoftwareProtectionPlatform`, 0); err == nil {
		winAttrs["kms_host_configured"] = k.String("KeyManagementServiceName")
		winAttrs["kms_port_configured"] = k.String("KeyManagementServicePort")
		if bk := k.String("BackupProductKeyDefault"); bk != "" && winAttrs["key"] == "" {
			keyAttrs(winAttrs, bk, opts)
		}
		k.Close()
	}

	// 3. État d'activation (WMI SoftwareLicensingProduct, lecture seule).
	props := []string{"Name", "Description", "ApplicationID", "LicenseStatus", "PartialProductKey", "ProductKeyChannel",
		"GracePeriodRemaining", "KeyManagementServiceMachine", "KeyManagementServicePort",
		"DiscoveredKeyManagementServiceMachineName", "LicenseFamily", "ID"}
	rows, err := winutil.WMIQuery(ctx, `root\cimv2`, "SELECT "+strings.Join(props, ",")+" FROM SoftwareLicensingProduct WHERE PartialProductKey IS NOT NULL", props)
	if err != nil {
		// Repli sans ProductKeyChannel (absente sur les anciennes versions).
		p2 := []string{"Name", "Description", "ApplicationID", "LicenseStatus", "PartialProductKey", "GracePeriodRemaining", "KeyManagementServiceMachine", "LicenseFamily", "ID"}
		rows, err = winutil.WMIQuery(ctx, `root\cimv2`, "SELECT "+strings.Join(p2, ",")+" FROM SoftwareLicensingProduct WHERE PartialProductKey IS NOT NULL", p2)
	}
	if err != nil {
		warns = append(warns, collect.Warning{Level: "warn", Message: "état d'activation indisponible (WMI SoftwareLicensingProduct) : " + err.Error()})
	}
	gotWindows := false
	for _, r := range rows {
		app := strings.ToLower(r["ApplicationID"])
		attrs := map[string]string{
			"status": LicenseStatus(r["LicenseStatus"]), "status_code": r["LicenseStatus"],
			"channel": Channel(r["ProductKeyChannel"], r["Description"]), "description": r["Description"],
			"grace_minutes": r["GracePeriodRemaining"], "license_family": r["LicenseFamily"],
			"kms_host": firstNonEmpty(r["KeyManagementServiceMachine"], r["DiscoveredKeyManagementServiceMachineName"]),
			"kms_port": r["KeyManagementServicePort"], "partial_key": r["PartialProductKey"], "sku_id": r["ID"],
		}
		if r["KeyManagementServicePort"] == "0" {
			delete(attrs, "kms_port")
		}
		switch app {
		case AppWindows:
			gotWindows = true
			for k, v := range winAttrs {
				attrs[k] = v
			}
			if attrs["key"] == "" || (!opts.IncludeKeys && !strings.HasSuffix(attrs["key"], strings.ToUpper(r["PartialProductKey"]))) {
				attrs["key"] = MaskPartial(r["PartialProductKey"])
				delete(attrs, "key_full")
			}
			add("windows", winName, "", []string{"installed"}, attrs)
		case AppOffice:
			attrs["key"] = MaskPartial(r["PartialProductKey"])
			add("office", r["Name"], "", []string{r["Name"]}, attrs)
		default:
			attrs["key"] = MaskPartial(r["PartialProductKey"])
			add("other", r["Name"], "", []string{app, r["Name"]}, attrs)
		}
	}
	if !gotWindows {
		add("windows", winName, "", []string{"installed"}, winAttrs)
	}

	// 4. Office 2010 (OSPP) — classe distincte.
	if rows, err := winutil.WMIQuery(ctx, `root\cimv2`, "SELECT Name,Description,LicenseStatus,PartialProductKey FROM OfficeSoftwareProtectionProduct WHERE PartialProductKey IS NOT NULL",
		[]string{"Name", "Description", "LicenseStatus", "PartialProductKey"}); err == nil {
		for _, r := range rows {
			add("office", r["Name"], "", []string{"ospp", r["Name"]}, map[string]string{
				"status": LicenseStatus(r["LicenseStatus"]), "channel": Channel("", r["Description"]),
				"key": MaskPartial(r["PartialProductKey"]), "partial_key": r["PartialProductKey"], "source": "OSPP",
			})
		}
	}

	// 5. Office Click-to-Run : canal de mise à jour et produits.
	if k, err := winutil.Open(winutil.HKLM, `SOFTWARE\Microsoft\Office\ClickToRun\Configuration`, winutil.View64); err == nil {
		add("office-c2r", "Microsoft 365 / Office Click-to-Run", k.String("VersionToReport"), []string{"c2r"}, map[string]string{
			"products": k.String("ProductReleaseIds"), "platform": k.String("Platform"),
			"channel":           c2rChannel(firstNonEmpty(k.String("UpdateChannel"), k.String("CDNBaseUrl"))),
			"shared_activation": k.String("SharedComputerLicensing"),
		})
		k.Close()
	}
	return out, warns
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

// c2rChannel traduit l'URL de canal Office en nom.
func c2rChannel(u string) string {
	l := strings.ToLower(u)
	switch {
	case strings.Contains(l, "492350f6-3a01-4f97-b9c0-c7c6ddf67d60"):
		return "Current"
	case strings.Contains(l, "55336b82-a18d-4dd6-b5f6-9e5095c314a6"):
		return "Monthly Enterprise"
	case strings.Contains(l, "7ffbc6bf-bc32-4f92-8982-f9dd17fd3114"):
		return "Semi-Annual Enterprise"
	case strings.Contains(l, "b8f9b850-328d-4355-9145-c59439a0c4cf"):
		return "Semi-Annual Enterprise (Preview)"
	case strings.Contains(l, "64256afe-f5d9-4f86-8936-8840a6a4f5be"):
		return "Current (Preview)"
	case strings.Contains(l, "5440fd1f-7ecb-4221-8110-145efaa6372f"):
		return "Beta"
	case strings.Contains(l, "f2e724c1-748f-4b47-8fb8-8e0d210e9208"):
		return "LTSC 2019"
	case strings.Contains(l, "5030841d-c919-4594-8d2d-84ae4f96e58e"):
		return "LTSC 2021"
	case strings.Contains(l, "7983bac0-e531-40cf-be00-fd24fe66619c"):
		return "LTSC 2024"
	}
	return u
}
