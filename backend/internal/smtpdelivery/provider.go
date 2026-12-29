package smtpdelivery

import (
	"context"
	"crypto/tls"
	"log/slog"
	"net"
	"net/smtp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/emaildelivery"
	"github.com/go-errors/errors"
)

const deliveryTimeout = 15 * time.Second

type Provider struct {
	config    Config
	address   string
	tlsConfig *tls.Config
}

var _ emaildelivery.Provider = (*Provider)(nil)

func New(config Config) (*Provider, error) {
	config, err := config.validate()
	if err != nil {
		return nil, err
	}
	var tlsConfig tls.Config
	tlsConfig.ServerName = config.Host
	tlsConfig.MinVersion = tls.VersionTLS12
	return &Provider{
		config: config,
		address: net.JoinHostPort(
			config.Host,
			strconv.Itoa(config.Port),
		),
		tlsConfig: &tlsConfig,
	}, nil
}

func (p *Provider) SendCode(ctx context.Context, recipient, code string) error {
	message, err := emaildelivery.CodeMessage(recipient, code)
	if err != nil {
		return err
	}
	body, err := p.encode(message)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, deliveryTimeout)
	defer cancel()
	failure := func(stage string) error {
		slog.WarnContext(ctx, "email delivery failed", "stage", stage)
		if err := ctx.Err(); err != nil {
			return errors.Wrap(err, 0)
		}
		return errors.WrapPrefix(domain.ErrEmailDelivery, stage, 0)
	}
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", p.address)
	if err != nil {
		return failure("connect")
	}
	defer func() { _ = conn.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return failure("deadline")
	}
	transport := conn
	if p.config.Port == 465 {
		tlsConn := tls.Client(conn, p.tlsConfig)
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			return failure("tls")
		}
		transport = tlsConn
	}
	client, err := smtp.NewClient(transport, p.config.Host)
	if err != nil {
		return failure("greeting")
	}
	defer func() { _ = client.Close() }()
	if p.config.Port == 587 {
		if ok, _ := client.Extension("STARTTLS"); !ok {
			return failure("starttls required")
		}
		if err := client.StartTLS(p.tlsConfig); err != nil {
			return failure("starttls")
		}
	}
	if state, ok := client.TLSConnectionState(); !ok || !state.HandshakeComplete {
		return failure("tls required")
	}
	if ok, mechanisms := client.Extension("AUTH"); !ok || !slices.Contains(
		strings.Fields(mechanisms),
		"PLAIN",
	) {
		return failure("authentication required")
	}
	if err := client.Auth(smtp.PlainAuth(
		"",
		p.config.Username,
		p.config.Password,
		p.config.Host,
	)); err != nil {
		return failure("authenticate")
	}
	if err := client.Mail(p.config.From); err != nil {
		return failure("sender")
	}
	if err := client.Rcpt(message.Recipient); err != nil {
		return failure("recipient")
	}
	writer, err := client.Data()
	if err != nil {
		return failure("data")
	}
	if _, err := writer.Write(body); err != nil {
		return failure("body")
	}
	if err := writer.Close(); err != nil {
		return failure("acceptance")
	}
	_ = client.Quit()
	slog.InfoContext(ctx, "email accepted by SMTP relay")
	return nil
}
