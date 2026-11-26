package pefile

import (
	"crypto/x509"
	"debug/pe"
	"encoding/asn1"
	"encoding/binary"
	"errors"
	"io"
	"math/big"
	"os"
)

type bigInt = big.Int

// Signer renvoie le sujet (CN) du certificat signataire Authenticode embarqué,
// sans vérification de confiance (celle-ci est faite par WinVerifyTrust sous Windows).
func Signer(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	pf, err := pe.NewFile(f)
	if err != nil {
		return "", err
	}
	var d pe.DataDirectory
	switch oh := pf.OptionalHeader.(type) {
	case *pe.OptionalHeader32:
		if oh.NumberOfRvaAndSizes > dirSecurity {
			d = oh.DataDirectory[dirSecurity]
		}
	case *pe.OptionalHeader64:
		if oh.NumberOfRvaAndSizes > dirSecurity {
			d = oh.DataDirectory[dirSecurity]
		}
	}
	pf.Close()
	if d.VirtualAddress == 0 || d.Size < 8 || d.Size > 16<<20 {
		return "", errors.New("pas de signature embarquée")
	}
	// Pour le répertoire sécurité, VirtualAddress est un offset fichier.
	buf := make([]byte, d.Size)
	if _, err := f.ReadAt(buf, int64(d.VirtualAddress)); err != nil && err != io.EOF {
		return "", err
	}
	l := binary.LittleEndian.Uint32(buf[0:])
	if l < 8 || int(l) > len(buf) {
		return "", errors.New("WIN_CERTIFICATE invalide")
	}
	return signerFromPKCS7(buf[8:l])
}

type contentInfo struct {
	ContentType asn1.ObjectIdentifier
	Content     asn1.RawValue `asn1:"explicit,tag:0"`
}

type signedData struct {
	Version          int
	DigestAlgorithms asn1.RawValue
	ContentInfo      asn1.RawValue
	Certificates     asn1.RawValue `asn1:"optional,tag:0"`
	CRLs             asn1.RawValue `asn1:"optional,tag:1"`
	SignerInfos      []signerInfo  `asn1:"set"`
}

type issuerAndSerial struct {
	Issuer asn1.RawValue
	Serial asn1.RawValue
}

type signerInfo struct {
	Version int
	IAS     issuerAndSerial
	Rest    asn1.RawValue `asn1:"optional"`
}

func signerFromPKCS7(der []byte) (string, error) {
	var ci contentInfo
	if _, err := asn1.Unmarshal(der, &ci); err != nil {
		return "", err
	}
	var sd signedData
	if _, err := asn1.Unmarshal(ci.Content.Bytes, &sd); err != nil {
		return "", err
	}
	certs, err := x509.ParseCertificates(sd.Certificates.Bytes)
	if err != nil || len(certs) == 0 {
		return "", errors.New("aucun certificat dans la signature")
	}
	if len(sd.SignerInfos) > 0 {
		ias := sd.SignerInfos[0].IAS
		for _, c := range certs {
			if string(c.RawIssuer) == string(ias.Issuer.FullBytes) {
				var serial asn1.RawValue
				if _, err := asn1.Unmarshal(ias.Serial.FullBytes, &serial); err == nil && c.SerialNumber.Cmp(new(bigInt).SetBytes(serial.Bytes)) == 0 {
					return subjectName(c), nil
				}
			}
		}
	}
	// Repli : le certificat qui n'est l'émetteur d'aucun autre (feuille).
	for _, c := range certs {
		leaf := true
		for _, o := range certs {
			if o != c && string(o.RawIssuer) == string(c.RawSubject) {
				leaf = false
				break
			}
		}
		if leaf && !c.IsCA {
			return subjectName(c), nil
		}
	}
	return subjectName(certs[0]), nil
}

func subjectName(c *x509.Certificate) string {
	if c.Subject.CommonName != "" {
		return c.Subject.CommonName
	}
	return c.Subject.String()
}
