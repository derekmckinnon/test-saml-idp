package idp

import (
	"crypto/x509"
	"encoding/pem"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateDevelopmentCertificate(t *testing.T) {
	cert, key, err := GenerateDevelopmentCertificateAndKey()
	require.NoError(t, err)
	require.NotNil(t, cert)
	require.NotNil(t, key)

	if assert.Len(t, cert.Subject.Organization, 1) {
		assert.Equal(t, cert.Subject.Organization[0], "Test SAML IdP")
	}
	assert.Equal(t, cert.KeyUsage, x509.KeyUsageDigitalSignature|x509.KeyUsageKeyEncipherment)
}

func TestGenerateSelfSignedTLSCertificate(t *testing.T) {
	cert, err := GenerateSelfSignedTLSCertificate("localhost", "127.0.0.1", "idp.example.test")
	require.NoError(t, err)
	require.NotNil(t, cert.Leaf)

	assert.ElementsMatch(t, []string{"localhost", "idp.example.test"}, cert.Leaf.DNSNames)
	if assert.Len(t, cert.Leaf.IPAddresses, 1) {
		assert.True(t, cert.Leaf.IPAddresses[0].Equal(net.ParseIP("127.0.0.1")))
	}
	assert.Contains(t, cert.Leaf.ExtKeyUsage, x509.ExtKeyUsageServerAuth)
	assert.NoError(t, cert.Leaf.VerifyHostname("idp.example.test"))
}

func TestLoadTLSCertificate(t *testing.T) {
	cert, err := GenerateSelfSignedTLSCertificate("localhost")
	require.NoError(t, err)

	keyBytes, err := x509.MarshalPKCS8PrivateKey(cert.PrivateKey)
	require.NoError(t, err)

	dir := t.TempDir()
	certPath := filepath.Join(dir, "tls.crt")
	keyPath := filepath.Join(dir, "tls.key")
	writePem(t, certPath, "CERTIFICATE", cert.Certificate[0])
	writePem(t, keyPath, "PRIVATE KEY", keyBytes)

	loaded, err := LoadTLSCertificate(certPath, keyPath)
	require.NoError(t, err)
	assert.Equal(t, cert.Certificate[0], loaded.Certificate[0])
}

func writePem(t *testing.T, path, blockType string, data []byte) {
	t.Helper()
	err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: blockType, Bytes: data}), 0o600)
	require.NoError(t, err)
}
