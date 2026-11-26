package certs

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"testing"
	"time"
)

func TestEntity(t *testing.T) {
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tpl := &x509.Certificate{
		SerialNumber: big.NewInt(42), Subject: pkix.Name{CommonName: "Racine maison"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(20 * 24 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &k.PublicKey, k)
	if err != nil {
		t.Fatal(err)
	}
	e, err := Entity(der, CertInfo{Location: "LocalMachine", Store: "Root"})
	if err != nil {
		t.Fatal(err)
	}
	if e.Name != "Racine maison" || e.Attrs["self_signed"] != "true" || e.Attrs["root_origin"] != "added" || e.Attrs["eku"] != "serverAuth" {
		t.Fatalf("%+v", e)
	}
	if len(e.Attrs["thumbprint"]) != 40 {
		t.Fatal("empreinte")
	}
}
