package smtpdelivery

import (
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"unicode"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/emaildelivery"
	"github.com/go-errors/errors"
)

type Config struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	Origin   string
}

func FromEnvironment() (*Provider, error) {
	host, port := os.Getenv("SMTP_HOST"), os.Getenv("SMTP_PORT")
	username, password, from := os.Getenv("SMTP_USERNAME"), os.Getenv("SMTP_PASSWORD"), os.Getenv("SMTP_FROM")
	if host == "" && port == "" && username == "" && password == "" && from == "" {
		return nil, nil
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil {
		return nil, errors.Wrap(domain.ErrEmailConfiguration, 0)
	}
	origin := os.Getenv("APP_ORIGIN")
	if origin == "" {
		origin = "https://climblive.app"
	}
	return New(Config{
		Host:     host,
		Port:     portNumber,
		Username: username,
		Password: password,
		From:     from,
		Origin:   origin,
	})
}

func (c Config) validate() (Config, error) {
	invalid := func() (Config, error) { return Config{}, errors.Wrap(domain.ErrEmailConfiguration, 0) }
	if c.Host == "" || len(c.Host) > 253 || (c.Port != 465 && c.Port != 587) ||
		c.Username == "" ||
		c.Password == "" {
		return invalid()
	}
	if net.ParseIP(c.Host) == nil {
		for _, label := range strings.Split(c.Host, ".") {
			if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' || strings.ContainsFunc(label, func(r rune) bool {
				valid := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-'
				return !valid
			}) {
				return invalid()
			}
		}
	}
	if strings.ContainsFunc(c.Username+c.Password, unicode.IsControl) {
		return invalid()
	}
	from, err := emaildelivery.Mailbox(c.From)
	if err != nil {
		return invalid()
	}
	c.From = from
	u, err := url.Parse(c.Origin)
	if err != nil || len(c.Origin) > 400 || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.ContainsAny(c.Origin, "\"\\") || strings.ContainsFunc(c.Origin, func(r rune) bool { return r < 33 || r > 126 }) {
		return invalid()
	}
	local := strings.EqualFold(u.Hostname(), "localhost")
	if ip := net.ParseIP(u.Hostname()); ip != nil {
		local = ip.IsLoopback()
	}
	if u.Scheme != "https" && (u.Scheme != "http" || !local) {
		return invalid()
	}
	host := strings.ToLower(u.Host)
	if u.Scheme == "https" && u.Port() == "443" || u.Scheme == "http" && u.Port() == "80" {
		host = strings.TrimSuffix(host, ":"+u.Port())
	}
	c.Origin = u.Scheme + "://" + host
	return c, nil
}
