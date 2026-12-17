package main

import (
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	idp "github.com/derekmckinnon/test-saml-idp"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/spf13/viper"
	"net/url"
	"slices"
)

func init() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	zerolog.SetGlobalLevel(zerolog.InfoLevel)

	viper.AutomaticEnv()
	viper.SetConfigName("config")
	viper.SetConfigType("yml")
	viper.AddConfigPath("/etc/test-saml-idp/")
	viper.AddConfigPath(".")

	viper.SetDefault("Host", "http://localhost:8080")
}

func main() {
	config, err := loadConfig()
	if err != nil {
		log.Fatal().Err(err).Msg("error loading configuration")
	}

	log.Info().Msg("Loading certificate and key")
	cert, key := loadCertificateAndKey(config)

	tlsCert := loadTLSCertificate(config)

	server := idp.New(idp.ServerOptions{
		Config:         config,
		Key:            key,
		Certificate:    cert,
		TLSCertificate: tlsCert,
	})

	log.Info().Msg("Loading users")
	err = server.LoadUsers(config.Users)
	if err != nil {
		log.Fatal().Err(err).Msg("error loading users")
	}

	log.Info().Msg("Loading services")
	err = server.LoadServices(config.Services)
	if err != nil {
		log.Fatal().Err(err).Msg("error loading services")
	}

	log.Info().Msg("Starting server")
	if err = server.Run(); err != nil {
		log.Fatal().Err(err).Msg("error running server")
	}
}

func loadCertificateAndKey(config *idp.Config) (*x509.Certificate, *rsa.PrivateKey) {
	certPath, keyPath := config.CertificatePath, config.KeyPath

	if certPath == "" || keyPath == "" {
		log.Info().Msg("Generating development certificate")
		cert, key, err := idp.GenerateDevelopmentCertificateAndKey()
		if err != nil {
			log.Fatal().Err(err).Msg("could not generate development certificate")
		}

		return cert, key
	}

	log.Info().Str("path", config.CertificatePath).Msg("Loading certificate from the filesystem")
	cert, err := idp.LoadCertificatePem(config.CertificatePath)
	if err != nil {
		log.Fatal().Err(err).Msg("error loading certificate")
	}

	log.Info().Str("path", config.KeyPath).Msg("Loading private key from the filesystem")
	key, err := idp.LoadPrivateKeyPem(config.KeyPath)
	if err != nil {
		log.Fatal().Err(err).Msg("error loading private key")
	}

	return cert, key
}

func loadTLSCertificate(config *idp.Config) *tls.Certificate {
	options := config.TLS
	if !options.IsEnabled() {
		return nil
	}

	host, err := url.Parse(config.Host)
	if err != nil {
		log.Fatal().Err(err).Msg("cannot parse host URL")
	}

	if host.Scheme != "https" {
		log.Warn().Str("host", config.Host).Msg("TLS is enabled but the host URL does not use https; SAML metadata and redirects will advertise the wrong scheme")
	}

	if options.CertificatePath == "" || options.KeyPath == "" {
		hosts := []string{"localhost", "127.0.0.1", "::1"}
		if hostname := host.Hostname(); hostname != "" && !slices.Contains(hosts, hostname) {
			hosts = append(hosts, hostname)
		}

		log.Info().Strs("hosts", hosts).Msg("Generating self-signed TLS certificate")
		cert, err := idp.GenerateSelfSignedTLSCertificate(hosts...)
		if err != nil {
			log.Fatal().Err(err).Msg("could not generate self-signed TLS certificate")
		}

		return cert
	}

	log.Info().Str("certificate", options.CertificatePath).Str("key", options.KeyPath).Msg("Loading TLS certificate and key from the filesystem")
	cert, err := idp.LoadTLSCertificate(options.CertificatePath, options.KeyPath)
	if err != nil {
		log.Fatal().Err(err).Msg("error loading TLS certificate and key")
	}

	return cert
}

func loadConfig() (*idp.Config, error) {
	envBindings := map[string]string{
		"Host":            "HOST",
		"tls.enabled":     "TLS_ENABLED",
		"tls.certificate": "TLS_CERTIFICATE",
		"tls.key":         "TLS_KEY",
	}

	for key, env := range envBindings {
		if err := viper.BindEnv(key, env); err != nil {
			return nil, err
		}
	}

	err := viper.ReadInConfig()
	if err != nil {
		return nil, err
	}

	config := &idp.Config{}
	err = viper.Unmarshal(config)
	if err != nil {
		return nil, err
	}

	return config, nil
}
