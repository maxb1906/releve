// Package certs relève les certificats des magasins LocalMachine et CurrentUser.
package certs

import (
	"crypto/sha1"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"strings"
	"time"

	"github.com/maxb1906/releve/internal/collect"
	"github.com/maxb1906/releve/internal/snapshot"
)

// Collector relève les magasins de certificats.
type Collector struct{}

func (Collector) Name() string     { return "certs" }
func (Collector) NeedsAdmin() bool { return false }

// Stores relevés.
var Stores = []string{"My", "Root", "CA", "TrustedPeople", "TrustedPublisher", "Disallowed", "AuthRoot"}

// CertInfo complète un certificat de ce que seul le magasin connaît.
type CertInfo struct {
	Location      string // LocalMachine, CurrentUser
	Store         string
	HasPrivateKey bool
	Exportable    string // true, false, "" (inconnu)
	InAuthRoot    bool   // présent dans le programme de racines (AuthRoot)
	FriendlyName  string
}

var ekuNames = map[x509.ExtKeyUsage]string{
	x509.ExtKeyUsageAny: "any", x509.ExtKeyUsageServerAuth: "serverAuth", x509.ExtKeyUsageClientAuth: "clientAuth",
	x509.ExtKeyUsageCodeSigning: "codeSigning", x509.ExtKeyUsageEmailProtection: "emailProtection",
	x509.ExtKeyUsageTimeStamping: "timeStamping", x509.ExtKeyUsageOCSPSigning: "ocspSigning",
	x509.ExtKeyUsageIPSECEndSystem: "ipsecEndSystem", x509.ExtKeyUsageIPSECTunnel: "ipsecTunnel", x509.ExtKeyUsageIPSECUser: "ipsecUser",
	x509.ExtKeyUsageMicrosoftServerGatedCrypto: "msSGC", x509.ExtKeyUsageNetscapeServerGatedCrypto: "nsSGC",
	x509.ExtKeyUsageMicrosoftCommercialCodeSigning: "msCommercialCodeSigning", x509.ExtKeyUsageMicrosoftKernelCodeSigning: "msKernelCodeSigning",
}

// IsMicrosoftRoot reconnaît les racines livrées par Microsoft avec Windows.
func IsMicrosoftRoot(c *x509.Certificate) bool {
	s := strings.ToLower(c.Subject.String())
	for _, k := range []string{"microsoft", "copyright (c) 1997 microsoft corp", "thawte timestamping ca",
		"verisign time stamping", "no liability accepted, (c)97 verisign", "symantec enterprise mobile root"} {
		if strings.Contains(s, k) {
			return true
		}
	}
	return false
}

// Entity convertit un certificat en entité.
func Entity(der []byte, ci CertInfo) (collect.Entity, error) {
	c, err := x509.ParseCertificate(der)
	sha1sum := sha1.Sum(der)
	thumb := strings.ToUpper(hex.EncodeToString(sha1sum[:]))
	if err != nil {
		return collect.Entity{
			Key:      snapshot.MakeKey(snapshot.CatCert, ci.Location, ci.Store, thumb),
			Category: snapshot.CatCert, Kind: strings.ToLower(ci.Location + "/" + ci.Store), Name: "(certificat illisible)",
			Attrs: map[string]string{"thumbprint": thumb, "store": ci.Store, "location": ci.Location, "parse_error": err.Error()},
		}, nil
	}
	sha256sum := sha256.Sum256(der)
	var ekus []string
	for _, e := range c.ExtKeyUsage {
		if n, ok := ekuNames[e]; ok {
			ekus = append(ekus, n)
		}
	}
	for _, o := range c.UnknownExtKeyUsage {
		ekus = append(ekus, o.String())
	}
	selfSigned := string(c.RawIssuer) == string(c.RawSubject) && c.CheckSignatureFrom(c) == nil
	name := c.Subject.CommonName
	if name == "" {
		name = c.Subject.String()
	}
	if name == "" && ci.FriendlyName != "" {
		name = ci.FriendlyName
	}
	attrs := map[string]string{
		"thumbprint": thumb, "sha256": strings.ToUpper(hex.EncodeToString(sha256sum[:])),
		"subject": c.Subject.String(), "issuer": c.Issuer.String(), "serial": strings.ToUpper(c.SerialNumber.Text(16)),
		"not_before": c.NotBefore.UTC().Format(time.RFC3339), "not_after": c.NotAfter.UTC().Format(time.RFC3339),
		"sig_alg": c.SignatureAlgorithm.String(), "pubkey_alg": c.PublicKeyAlgorithm.String(),
		"store": ci.Store, "location": ci.Location, "is_ca": boolStr(c.IsCA),
	}
	if len(ekus) > 0 {
		attrs["eku"] = strings.Join(ekus, ",")
	}
	if len(c.DNSNames) > 0 {
		attrs["dns_names"] = strings.Join(c.DNSNames, ",")
	}
	if selfSigned {
		attrs["self_signed"] = "true"
	}
	if ci.HasPrivateKey {
		attrs["private_key"] = "true"
		if ci.Exportable != "" {
			attrs["exportable"] = ci.Exportable
		}
	}
	if ci.FriendlyName != "" {
		attrs["friendly_name"] = ci.FriendlyName
	}
	if strings.EqualFold(ci.Store, "Root") {
		switch {
		case IsMicrosoftRoot(c):
			attrs["root_origin"] = "microsoft"
		case ci.InAuthRoot:
			attrs["root_origin"] = "root-program"
		default:
			attrs["root_origin"] = "added"
		}
	}
	return collect.Entity{
		Key:      snapshot.MakeKey(snapshot.CatCert, ci.Location, ci.Store, thumb),
		Category: snapshot.CatCert, Kind: strings.ToLower(ci.Location + "/" + ci.Store),
		Name: name, Publisher: c.Issuer.CommonName, Version: c.NotAfter.UTC().Format("2006-01-02"),
		Attrs: attrs,
	}, nil
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
