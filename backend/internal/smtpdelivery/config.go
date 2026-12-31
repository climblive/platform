package smtpdelivery

import (
	"net"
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
	return New(Config{
		Host:     host,
		Port:     portNumber,
		Username: username,
		Password: password,
		From:     from,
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
	return c, nil
}
