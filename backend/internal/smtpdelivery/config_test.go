package smtpdelivery

import (
	"testing"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/stretchr/testify/require"
)

func fixtureConfig() Config {
	return Config{
		Host:     "smtp.example.test",
		Port:     587,
		Username: "fixture-user",
		Password: "fixture-password",
		From:     "sender@example.test",
		Origin:   "https://climblive.app",
	}
}

func TestFromEnvironment(t *testing.T) {
	for name, value := range map[string]string{
		"SMTP_HOST": "smtp.example.test", "SMTP_PORT": "587", "SMTP_USERNAME": "fixture-user",
		"SMTP_PASSWORD": "spaces $ ` quotes \" \\ % ' stay literal", "SMTP_FROM": "sender@EXAMPLE.TEST",
		"APP_ORIGIN": "https://LABS.climblive.app:443",
	} {
		t.Setenv(name, value)
	}
	provider, err := FromEnvironment()
	require.NoError(t, err)
	require.Equal(t, "sender@example.test", provider.config.From)
	require.Equal(t, "https://labs.climblive.app", provider.config.Origin)
	require.Equal(t, "spaces $ ` quotes \" \\ % ' stay literal", provider.config.Password)
	require.Equal(t, "smtp.example.test", provider.tlsConfig.ServerName)
	require.False(t, provider.tlsConfig.InsecureSkipVerify)
	for _, name := range []string{
		"SMTP_HOST",
		"SMTP_PORT",
		"SMTP_USERNAME",
		"SMTP_PASSWORD",
		"SMTP_FROM",
	} {
		t.Setenv(name, "")
	}
	provider, err = FromEnvironment()
	require.NoError(t, err)
	require.Nil(t, provider)
	t.Setenv("SMTP_HOST", "smtp.example.test")
	_, err = FromEnvironment()
	require.ErrorIs(t, err, domain.ErrEmailConfiguration)
}

func TestConfigRejectsUnsafeSettings(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*Config)
	}{
		{name: "plaintext port", change: func(c *Config) { c.Port = 25 }},
		{name: "missing host", change: func(c *Config) { c.Host = "" }},
		{name: "host with port", change: func(c *Config) { c.Host = "smtp.example.test:587" }},
		{name: "host injection", change: func(c *Config) { c.Host = "smtp.example.test\r\nAUTH PLAIN" }},
		{name: "invalid dns label", change: func(c *Config) { c.Host = "-smtp.example.test" }},
		{name: "missing username", change: func(c *Config) { c.Username = "" }},
		{name: "missing password", change: func(c *Config) { c.Password = "" }},
		{name: "missing origin", change: func(c *Config) { c.Origin = "" }},
		{name: "untrusted origin", change: func(c *Config) { c.Origin = "http://climblive.app" }},
		{name: "origin injection", change: func(c *Config) { c.Origin = "https://climblive.app\r\nBcc: other@example.test" }},
		{name: "origin path", change: func(c *Config) { c.Origin = "https://climblive.app/admin" }},
		{name: "credential control", change: func(c *Config) { c.Password = "secret\x00password" }},
		{
			name:   "sender injection",
			change: func(c *Config) { c.From = "sender@example.test\r\nBcc: other@example.test" },
		},
		{
			name:   "multiple senders",
			change: func(c *Config) { c.From = "sender@example.test,other@example.test" },
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			config := fixtureConfig()
			test.change(&config)
			_, err := New(config)
			require.ErrorIs(t, err, domain.ErrEmailConfiguration)
			require.NotContains(t, err.Error(), "secret")
			require.NotContains(t, err.Error(), "password")
		})
	}
}
