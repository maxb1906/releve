//go:build windows

package winutil

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"time"

	ole "github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

// WithCOM exécute f sur un thread OS dédié avec COM initialisé (MTA).
// Le résultat est abandonné si ctx expire (le thread finit seul).
func WithCOM(ctx context.Context, f func() error) error {
	done := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer func() {
			if p := recover(); p != nil {
				done <- fmt.Errorf("panique COM : %v", p)
			}
		}()
		if err := ole.CoInitializeEx(0, ole.COINIT_MULTITHREADED); err != nil {
			// S_FALSE (déjà initialisé) est acceptable.
			if oe, ok := err.(*ole.OleError); !ok || oe.Code() != 1 {
				done <- fmt.Errorf("CoInitializeEx : %w", err)
				return
			}
		}
		defer ole.CoUninitialize()
		done <- f()
	}()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// WMIQuery exécute une requête WQL en lecture (ExecQuery uniquement, jamais ExecMethod
// ni Put) et renvoie les propriétés demandées sous forme de texte.
func WMIQuery(ctx context.Context, namespace, wql string, props []string) ([]map[string]string, error) {
	if strings.Contains(strings.ToLower(wql), "win32_product") {
		return nil, fmt.Errorf("Win32_Product est interdit (déclenche une vérification des MSI)")
	}
	var rows []map[string]string
	err := WithCOM(ctx, func() error {
		unk, err := oleutil.CreateObject("WbemScripting.SWbemLocator")
		if err != nil {
			return fmt.Errorf("SWbemLocator : %w", err)
		}
		defer unk.Release()
		loc, err := unk.QueryInterface(ole.IID_IDispatch)
		if err != nil {
			return err
		}
		defer loc.Release()
		svcV, err := oleutil.CallMethod(loc, "ConnectServer", nil, namespace)
		if err != nil {
			return fmt.Errorf("ConnectServer %s : %w", namespace, err)
		}
		svc := svcV.ToIDispatch()
		defer svc.Release()
		// wbemFlagReturnImmediately | wbemFlagForwardOnly = 0x30
		resV, err := oleutil.CallMethod(svc, "ExecQuery", wql, "WQL", 0x30)
		if err != nil {
			return fmt.Errorf("ExecQuery : %w", err)
		}
		res := resV.ToIDispatch()
		defer res.Release()
		return oleutil.ForEach(res, func(v *ole.VARIANT) error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			item := v.ToIDispatch()
			defer item.Release()
			row := map[string]string{}
			for _, p := range props {
				pv, err := oleutil.GetProperty(item, p)
				if err != nil {
					continue
				}
				row[p] = VariantString(pv)
				_ = pv.Clear()
			}
			rows = append(rows, row)
			return nil
		})
	})
	if ctx.Err() != nil {
		// Le thread COM peut encore écrire dans rows : on ne le lit pas.
		return nil, ctx.Err()
	}
	return rows, err
}

// VariantString convertit un VARIANT en texte (tableaux joints par des virgules).
func VariantString(v *ole.VARIANT) string {
	if v == nil {
		return ""
	}
	if v.VT&ole.VT_ARRAY != 0 {
		arr := v.ToArray()
		if arr == nil {
			return ""
		}
		var parts []string
		for _, x := range arr.ToValueArray() {
			parts = append(parts, fmt.Sprint(x))
		}
		return strings.Join(parts, ",")
	}
	switch x := v.Value().(type) {
	case nil:
		return ""
	case string:
		return x
	case bool:
		if x {
			return "true"
		}
		return "false"
	case time.Time:
		return x.Format(time.RFC3339)
	case *ole.IDispatch:
		return ""
	default:
		return fmt.Sprint(x)
	}
}

// Dispatch facilite la navigation dans les objets COM IDispatch.
type Dispatch struct{ D *ole.IDispatch }

// CreateDispatch instancie un objet COM par ProgID.
func CreateDispatch(progID string) (*Dispatch, error) {
	unk, err := oleutil.CreateObject(progID)
	if err != nil {
		return nil, err
	}
	defer unk.Release()
	d, err := unk.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return nil, err
	}
	return &Dispatch{d}, nil
}

// Release libère l'objet.
func (d *Dispatch) Release() {
	if d != nil && d.D != nil {
		d.D.Release()
	}
}

// Prop lit une propriété scalaire.
func (d *Dispatch) Prop(name string, args ...interface{}) (string, error) {
	v, err := oleutil.GetProperty(d.D, name, args...)
	if err != nil {
		return "", err
	}
	defer v.Clear()
	return VariantString(v), nil
}

// Obj lit une propriété objet.
func (d *Dispatch) Obj(name string, args ...interface{}) (*Dispatch, error) {
	v, err := oleutil.GetProperty(d.D, name, args...)
	if err != nil {
		return nil, err
	}
	o := v.ToIDispatch()
	if o == nil {
		return nil, fmt.Errorf("%s : objet nul", name)
	}
	return &Dispatch{o}, nil
}

// Each itère une collection COM.
func (d *Dispatch) Each(f func(item *Dispatch) error) error {
	return oleutil.ForEach(d.D, func(v *ole.VARIANT) error {
		o := v.ToIDispatch()
		if o == nil {
			return nil
		}
		item := &Dispatch{o}
		defer item.Release()
		return f(item)
	})
}
