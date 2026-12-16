package idp

import (
	"crypto"
	"crypto/tls"
	"crypto/x509"
)

type ServerOptions struct {
	Config      *Config
	Key         crypto.PrivateKey
	Certificate *x509.Certificate

	// Optional. When set, the server is served over HTTPS using this certificate
	TLSCertificate *tls.Certificate
}
