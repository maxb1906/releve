//go:build windows

package services

import (
	"context"
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/maxb1906/releve/internal/collect"
	"github.com/maxb1906/releve/internal/snapshot"
	"github.com/maxb1906/releve/internal/winutil"
)

func (Collector) Collect(ctx context.Context, _ *collect.Options) ([]collect.Entity, []collect.Warning) {
	var warns []collect.Warning
	states := map[string]uint32{}
	pids := map[string]uint32{}
	// SCM ouvert en simple énumération (jamais SC_MANAGER_ALL_ACCESS).
	h, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT|windows.SC_MANAGER_ENUMERATE_SERVICE)
	if err != nil {
		warns = append(warns, collect.Warning{Level: "warn", Message: "gestionnaire de services : " + err.Error()})
	} else {
		var needed, count, resume uint32
		var buf []byte
		size := uint32(256 << 10)
		for i := 0; i < 4; i++ {
			buf = make([]byte, size)
			err = windows.EnumServicesStatusEx(h, windows.SC_ENUM_PROCESS_INFO, windows.SERVICE_WIN32|windows.SERVICE_DRIVER,
				windows.SERVICE_STATE_ALL, &buf[0], size, &needed, &count, &resume, nil)
			if err != windows.ERROR_MORE_DATA {
				break
			}
			size = needed + 4096
			resume = 0
		}
		if err != nil {
			warns = append(warns, collect.Warning{Level: "warn", Message: fmt.Sprintf("EnumServicesStatusEx : %v", err)})
		} else if count > 0 {
			list := unsafe.Slice((*windows.ENUM_SERVICE_STATUS_PROCESS)(unsafe.Pointer(&buf[0])), count)
			for _, s := range list {
				n := strings.ToLower(windows.UTF16PtrToString(s.ServiceName))
				states[n] = s.ServiceStatusProcess.CurrentState
				pids[n] = s.ServiceStatusProcess.ProcessId
			}
		}
		windows.CloseServiceHandle(h)
	}

	k, err := winutil.Open(winutil.HKLM, `SYSTEM\CurrentControlSet\Services`, 0)
	if err != nil {
		return nil, append(warns, collect.Warning{Level: "error", Message: "clé Services illisible : " + err.Error()})
	}
	defer k.Close()
	sysRoot := winutil.SystemRoot()
	var out []collect.Entity
	for _, name := range k.SubKeys() {
		if ctx.Err() != nil {
			break
		}
		s, err := k.Sub(name)
		if err != nil {
			continue
		}
		typ, hasType := s.Int("Type")
		start, _ := s.Int("Start")
		image := s.String("ImagePath")
		if !hasType || (typ&0x3 == 0 && typ&0x30 == 0 && typ&0xC0 == 0) || (image == "" && typ&0x30 != 0) {
			s.Close()
			continue
		}
		delayed, _ := s.Int("DelayedAutostart")
		disp := s.String("DisplayName")
		if strings.HasPrefix(disp, "@") {
			disp = name
		}
		attrs := map[string]string{
			"start": StartType(start, delayed == 1), "account": ShortAccount(s.String("ObjectName")),
			"image_path": image, "type": KindOf(uint32(typ)), "service_name": name, "group": s.String("Group"),
		}
		if image != "" {
			attrs["binary"] = winutil.FixNTPath(winutil.Expand(winutil.ExePathFromCommand(image)), sysRoot)
		}
		if typ&0x30 != 0 && strings.Contains(strings.ToLower(image), "svchost") {
			if p, err := s.Sub("Parameters"); err == nil {
				attrs["service_dll"] = p.String("ServiceDll")
				p.Close()
			}
		}
		state := "inconnu"
		if st, ok := states[strings.ToLower(name)]; ok {
			state = State(st)
		} else if typ&0x40 != 0 && typ&0x80 == 0 {
			state = "modèle"
		}
		attrs["state"] = state
		if pid := pids[strings.ToLower(name)]; pid != 0 {
			attrs["pid"] = fmt.Sprint(pid)
			attrs["volatile_pid"] = "true"
		}
		for kk, v := range attrs {
			if v == "" {
				delete(attrs, kk)
			}
		}
		s.Close()
		norm := NormalizeName(name, uint32(typ))
		if disp == "" {
			disp = name
		}
		out = append(out, collect.Entity{
			Key: snapshot.MakeKey(snapshot.CatService, KindOf(uint32(typ)), norm), Category: snapshot.CatService,
			Kind: KindOf(uint32(typ)), Name: disp, Version: attrs["start"] + " · " + state, Attrs: attrs,
		})
	}
	return out, warns
}
