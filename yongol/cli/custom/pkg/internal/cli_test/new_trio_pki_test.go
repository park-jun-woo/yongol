//ff:func feature=cli type=test-helper control=sequence
//ff:what newTrioPKI — CA 둘, 127.0.0.1의 서버 인증서, URI SAN(urn:trio:peer)을 가진 클라이언트 인증서를 만들어 임시 폴더에 쓴다
package cli_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"net/url"
	"path/filepath"
	"testing"
	"time"
)

// newTrioPKI makes the certificates of a test and the files the server reads.
func newTrioPKI(t *testing.T) trioPKI {
	t.Helper()
	uri := &url.URL{Scheme: "urn", Opaque: "trio:peer"}
	issue := func(name string, ca *tls.Certificate) *tls.Certificate {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		serial, _ := rand.Int(rand.Reader, big.NewInt(1<<62))
		cert := &x509.Certificate{
			SerialNumber: serial, Subject: pkix.Name{CommonName: name},
			NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
			KeyUsage: x509.KeyUsageDigitalSignature, BasicConstraintsValid: true,
			ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
			IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)}, URIs: []*url.URL{uri},
		}
		parent, signer := cert, key
		if ca == nil {
			cert.IsCA, cert.KeyUsage, cert.ExtKeyUsage = true, x509.KeyUsageCertSign, nil
			cert.IPAddresses, cert.URIs = nil, nil
		} else {
			parent, signer = ca.Leaf, ca.PrivateKey.(*ecdsa.PrivateKey)
		}
		der, err := x509.CreateCertificate(rand.Reader, cert, parent, &key.PublicKey, signer)
		if err != nil {
			t.Fatal(err)
		}
		leaf, err := x509.ParseCertificate(der)
		if err != nil {
			t.Fatal(err)
		}
		return &tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}
	}
	ca, other := issue("trio CA", nil), issue("other CA", nil)
	server := issue("server", ca)
	key, err := x509.MarshalPKCS8PrivateKey(server.PrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	dir := writeTree(t, map[string]string{
		"ca.pem":   string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: ca.Certificate[0]})),
		"cert.pem": string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate[0]})),
		"key.pem":  string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key})),
	})
	roots := x509.NewCertPool()
	roots.AddCert(ca.Leaf)
	// GetClientCertificate shows the certificate even when the server does
	// not name its CA; Certificates would leave it out.
	show := func(client *tls.Certificate) *tls.Config {
		return &tls.Config{RootCAs: roots, ServerName: "127.0.0.1", GetClientCertificate: func(*tls.CertificateRequestInfo) (*tls.Certificate, error) { return client, nil }}
	}
	pki := trioPKI{none: show(&tls.Certificate{}), good: show(issue("client", ca)), foreign: show(issue("client", other))}
	pki.old = pki.good.Clone()
	pki.old.MaxVersion = tls.VersionTLS12
	cert, keyFile := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	pki.env = []string{"HTTP_CERT=" + cert, "HTTP_KEY=" + keyFile, "WS_CERT=" + cert, "WS_KEY=" + keyFile, "WS_CA=" + filepath.Join(dir, "ca.pem")}
	return pki
}
