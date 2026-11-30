//go:build windows

package firewall

import (
	"context"
	"strconv"
	"strings"

	"github.com/maxb1906/releve/internal/collect"
	"github.com/maxb1906/releve/internal/snapshot"
	"github.com/maxb1906/releve/internal/winutil"
)

func (Collector) Collect(ctx context.Context, _ *collect.Options) ([]collect.Entity, []collect.Warning) {
	var out []collect.Entity
	var warns []collect.Warning
	err := winutil.WithCOM(ctx, func() error {
		pol, err := winutil.CreateDispatch("HNetCfg.FwPolicy2")
		if err != nil {
			return err
		}
		defer pol.Release()
		cur, _ := pol.Prop("CurrentProfileTypes")
		curMask, _ := strconv.Atoi(cur)
		for _, p := range []struct {
			id   int
			name string
		}{{1, "domaine"}, {2, "privé"}, {4, "public"}} {
			enabled, _ := pol.Prop("FirewallEnabled", p.id)
			inb, _ := pol.Prop("DefaultInboundAction", p.id)
			outb, _ := pol.Prop("DefaultOutboundAction", p.id)
			active := "false"
			if curMask&p.id != 0 {
				active = "true"
			}
			out = append(out, collect.Entity{
				Key: snapshot.MakeKey(snapshot.CatFirewall, "profile", p.name), Category: snapshot.CatFirewall, Kind: "profile",
				Name: "Profil " + p.name, Version: map[string]string{"true": "activé", "false": "désactivé"}[enabled],
				Attrs: map[string]string{"active": active, "default_inbound": action(inb), "default_outbound": action(outb)},
			})
		}
		rules, err := pol.Obj("Rules")
		if err != nil {
			return err
		}
		defer rules.Release()
		seen := map[string]int{}
		return rules.Each(func(r *winutil.Dispatch) error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			get := func(n string) string { v, _ := r.Prop(n); return v }
			name := get("Name")
			dir := map[string]string{"1": "entrant", "2": "sortant"}[get("Direction")]
			app := get("ApplicationName")
			svc := get("ServiceName")
			proto := Protocol(get("Protocol"))
			lports := get("LocalPorts")
			prof, _ := strconv.Atoi(get("Profiles"))
			attrs := map[string]string{
				"direction": dir, "action": action(get("Action")), "enabled": get("Enabled"), "profiles": Profiles(prof),
				"protocol": proto, "local_ports": lports, "remote_ports": get("RemotePorts"),
				"local_addresses": get("LocalAddresses"), "remote_addresses": get("RemoteAddresses"),
				"application": app, "service": svc, "group": get("Grouping"), "description": get("Description"),
			}
			for k, v := range attrs {
				if v == "" || v == "*" && (k == "local_addresses" || k == "remote_addresses") {
					delete(attrs, k)
				}
			}
			id := snapshot.MakeKey(snapshot.CatFirewall, "rule", dir, name, strings.ToLower(app), svc, proto, lports)
			seen[id]++
			if seen[id] > 1 {
				id += "#" + strconv.Itoa(seen[id])
			}
			state := "active"
			if attrs["enabled"] != "true" {
				state = "inactive"
			}
			out = append(out, collect.Entity{Key: id, Category: snapshot.CatFirewall, Kind: "rule", Name: name,
				Version: attrs["action"] + " · " + state, Attrs: attrs})
			return nil
		})
	})
	if ctx.Err() != nil {
		// Le thread COM peut encore écrire dans out : on abandonne le résultat.
		return nil, []collect.Warning{{Level: "error", Message: "pare-feu : délai dépassé"}}
	}
	if err != nil {
		warns = append(warns, collect.Warning{Level: "warn", Message: "pare-feu (INetFwPolicy2) : " + err.Error()})
	}
	return out, warns
}

func action(a string) string {
	switch a {
	case "0":
		return "bloquer"
	case "1":
		return "autoriser"
	}
	return a
}
