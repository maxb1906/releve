package licenses

import (
	"math/big"
	"strings"
	"testing"
)

// encodeKey est l'inverse de DecodeProductKey (format Windows 8+), pour les tests.
func encodeKey(key string) []byte {
	k := strings.ReplaceAll(key, "-", "")
	n := strings.IndexByte(k, 'N')
	s := k[:n] + k[n+1:]
	digits := append([]int{n}, nil...)
	for _, c := range s {
		digits = append(digits, strings.IndexRune(keyChars, c))
	}
	v := new(big.Int)
	for _, d := range digits {
		v.Mul(v, big.NewInt(24))
		v.Add(v, big.NewInt(int64(d)))
	}
	be := v.Bytes()
	id := make([]byte, 164)
	for i := 0; i < len(be); i++ {
		id[52+i] = be[len(be)-1-i]
	}
	id[66] |= 0x08
	return id
}

func TestDecodeProductKey(t *testing.T) {
	for _, k := range []string{"W269N-WFGWX-YVC9B-4J6C9-T83GX", "NPPR9-FWDCX-D2C8J-H872K-2YT43", "DPH2V-TTNVB-4X9Q3-TJR4H-KHJW4"} {
		got := DecodeProductKey(encodeKey(k))
		if got != k {
			t.Errorf("attendu %s, obtenu %s", k, got)
		}
	}
	if DecodeProductKey(make([]byte, 164)) != "" {
		t.Error("clé vide non détectée")
	}
}

func TestMask(t *testing.T) {
	if MaskKey("W269N-WFGWX-YVC9B-4J6C9-T83GX") != "XXXXX-XXXXX-XXXXX-XXXXX-T83GX" {
		t.Fatal(MaskKey("W269N-WFGWX-YVC9B-4J6C9-T83GX"))
	}
}

func TestMSDM(t *testing.T) {
	tbl := make([]byte, 56+29)
	copy(tbl, "MSDM")
	copy(tbl[56:], "W269N-WFGWX-YVC9B-4J6C9-T83GX")
	if ParseMSDM(tbl) != "W269N-WFGWX-YVC9B-4J6C9-T83GX" {
		t.Fatal("MSDM")
	}
}

func TestChannel(t *testing.T) {
	if Channel("", "Windows(R) Operating System, VOLUME_KMSCLIENT channel") != "Volume:GVLK" || Channel("OEM:DM", "") != "OEM" || Channel("Volume:MAK", "") != "Volume:MAK" {
		t.Fatal("canal")
	}
}
