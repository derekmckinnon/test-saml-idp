package idp

type Config struct {
	Host      string           `mapstructure:"host"`
	Services  []Service        `mapstructure:"services"`
	Users     []User           `mapstructure:"users"`
	LoginPage LoginPageOptions `mapstructure:"login_page"`

	// Optional. If empty, an auto-generated certificate and key will be used
	CertificatePath string `mapstructure:"certificate"`
	KeyPath         string `mapstructure:"key"`

	// Optional. The number of minutes that the SAML session is valid for. Defaults to 60
	SessionMaxAge int `mapstructure:"session_max_age"`

	// Optional. Serve the IdP over HTTPS
	TLS TLSOptions `mapstructure:"tls"`
}

type TLSOptions struct {
	// Serve over HTTPS. Implied when both CertificatePath and KeyPath are set.
	// If enabled without a certificate and key, a self-signed certificate is generated.
	Enabled bool `mapstructure:"enabled"`

	// Optional. PEM encoded certificate (chain) and private key used for HTTPS
	CertificatePath string `mapstructure:"certificate"`
	KeyPath         string `mapstructure:"key"`
}

// IsEnabled reports whether the server should be served over HTTPS
func (o TLSOptions) IsEnabled() bool {
	return o.Enabled || (o.CertificatePath != "" && o.KeyPath != "")
}

type Service struct {
	EntityId                 string `mapstructure:"entity_id"`
	AssertionConsumerService string `mapstructure:"assertion_consumer_service"`
}

type User struct {
	Username  string   `mapstructure:"username"`
	Email     string   `mapstructure:"email"`
	Password  string   `mapstructure:"password"`
	FirstName string   `mapstructure:"first_name"`
	LastName  string   `mapstructure:"last_name"`
	Groups    []string `mapstructure:"groups"`
}

type LoginPageOptions struct {
	Title       string `mapstructure:"title"`
	Description string `mapstructure:"description"`
	DumpUsers   bool   `mapstructure:"dump_users"`
}
