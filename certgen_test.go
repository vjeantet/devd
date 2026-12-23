package devd

import (
	"crypto/x509"
	"path/filepath"
	"testing"
)

func TestGenerateCert(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "certbundle")
	if err := GenerateCert(dst); err != nil {
		t.Fatal(err)
	}

	config, err := getTLSConfig(dst)
	if err != nil {
		t.Fatal(err)
	}

	cert, err := x509.ParseCertificate(config.Certificates[0].Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	for _, host := range []string{"localhost", "127.0.0.1", "app.localhost", "app.local"} {
		if err := cert.VerifyHostname(host); err != nil {
			t.Errorf("VerifyHostname(%q): %v", host, err)
		}
	}
}
