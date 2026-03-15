package config

type Config struct {
	Host string
	Port string
}

func NewConfig() *Config {
	return &Config{
		Host: "0.0.0.0",
		Port: "8080",
	}
}

func (c *Config) Address() string {
	return c.Host + ":" + c.Port
}
