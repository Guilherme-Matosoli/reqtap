package config

type Config struct {
	Host        string
	Port        string
	TLSPort     string
	CertPath    string
	KeyPath     string
	EnableHTTPS bool
	EnableMITM  bool
}

func NewConfig() *Config {
	return &Config{
		Host:        "0.0.0.0",
		Port:        "8080",
		TLSPort:     "8443",
		CertPath:    "certs/proxy.crt",
		KeyPath:     "certs/proxy.key",
		EnableHTTPS: false,
		EnableMITM:  false,
	}
}

func (c *Config) Address() string {
	return c.Host + ":" + c.Port
}

func (c *Config) TLSAddress() string {
	return c.Host + ":" + c.TLSPort
}

