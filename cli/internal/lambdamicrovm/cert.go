package lambdamicrovm

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"time"
)

// Certificate returns the self-signed certificate of the endpoints, making a
// new one when there is none or it expires soon. Clients trust the file cert.
func Certificate(cert, key string) (tls.Certificate, error) {
	if pair, err := tls.LoadX509KeyPair(cert, key); err == nil {
		if time.Until(pair.Leaf.NotAfter) > 30*24*time.Hour {
			return pair, nil
		}
	}
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	if err != nil {
		return tls.Certificate{}, err
	}
	// Not a CA: trusting this file trusts nothing but these names.
	template := &x509.Certificate{
		SerialNumber: serial, Subject: pkix.Name{CommonName: "lab-compute"},
		DNSNames:  []string{"*." + endpointDomain},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(1, 0, 0),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, private.Public(), private)
	if err != nil {
		return tls.Certificate{}, err
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		return tls.Certificate{}, err
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})
	for path, data := range map[string][]byte{key: keyPEM, cert: certPEM} {
		if err := os.WriteFile(path, data, 0o600); err != nil {
			return tls.Certificate{}, fmt.Errorf("save the endpoint certificate: %w; check the state directory", err)
		}
	}
	return tls.X509KeyPair(certPEM, keyPEM)
}
