package smtpdelivery

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"mime"
	"mime/multipart"
	"net"
	"net/mail"
	"net/textproto"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/stretchr/testify/require"
)

type serverOptions struct {
	implicitTLS bool
	startTLS    bool
	auth        bool
	rejectAt    string
	stallAt     string
	reached     chan struct{}
}

type transcript struct {
	plaintext []string
	encrypted []string
	body      string
	tls       tls.ConnectionState
	err       error
}

func certificate(t *testing.T) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	public, private, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	cert := &x509.Certificate{
		SerialNumber: big.NewInt(1), DNSNames: []string{"smtp.example.test"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true, IsCA: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, cert, cert, public, private)
	require.NoError(t, err)
	parsed, err := x509.ParseCertificate(der)
	require.NoError(t, err)
	roots := x509.NewCertPool()
	roots.AddCert(parsed)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: private}, roots
}

func localProvider(t *testing.T, options serverOptions) (*Provider, <-chan transcript) {
	t.Helper()
	cert, roots := certificate(t)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })
	config := fixtureConfig()
	if options.implicitTLS {
		config.Port = 465
	}
	provider, err := New(config)
	require.NoError(t, err)
	provider.address = listener.Addr().String()
	provider.tlsConfig.RootCAs = roots
	result := make(chan transcript, 1)
	go func() {
		var report transcript
		defer func() { result <- report }()
		conn, err := listener.Accept()
		if err != nil {
			report.err = err
			return
		}
		defer func() { _ = conn.Close() }()
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		if options.stallAt == "greeting" {
			close(options.reached)
			_, report.err = io.Copy(io.Discard, conn)
			return
		}
		tlsConfig := &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}
		if options.implicitTLS {
			secured := tls.Server(conn, tlsConfig)
			if err := secured.Handshake(); err != nil {
				report.err = err
				return
			}
			report.tls = secured.ConnectionState()
			conn = secured
		}
		_, _ = fmt.Fprint(conn, "220 local fixture\r\n")
		reader := textproto.NewReader(bufio.NewReader(conn))
		for {
			line, err := reader.ReadLine()
			if err != nil {
				report.err = err
				return
			}
			if report.tls.HandshakeComplete {
				report.encrypted = append(report.encrypted, line)
			} else {
				report.plaintext = append(report.plaintext, line)
			}
			command := strings.Fields(line)[0]
			if command == options.stallAt {
				close(options.reached)
				_, report.err = io.Copy(io.Discard, conn)
				return
			}
			if command == options.rejectAt {
				_, _ = fmt.Fprint(conn, "550 reflected fixture-password 012345 user@example.test\r\n")
				continue
			}
			switch command {
			case "EHLO":
				_, _ = fmt.Fprint(conn, "250-local fixture\r\n")
				if !report.tls.HandshakeComplete && options.startTLS {
					_, _ = fmt.Fprint(conn, "250-STARTTLS\r\n")
				}
				if report.tls.HandshakeComplete && options.auth {
					_, _ = fmt.Fprint(conn, "250-AUTH PLAIN\r\n")
				}
				_, _ = fmt.Fprint(conn, "250 OK\r\n")
			case "STARTTLS":
				_, _ = fmt.Fprint(conn, "220 begin TLS\r\n")
				secured := tls.Server(conn, tlsConfig)
				if err := secured.Handshake(); err != nil {
					report.err = err
					return
				}
				report.tls = secured.ConnectionState()
				conn = secured
				reader = textproto.NewReader(bufio.NewReader(conn))
			case "AUTH":
				_, _ = fmt.Fprint(conn, "235 authenticated\r\n")
			case "MAIL", "RCPT":
				_, _ = fmt.Fprint(conn, "250 OK\r\n")
			case "DATA":
				_, _ = fmt.Fprint(conn, "354 send message\r\n")
				body, err := io.ReadAll(reader.DotReader())
				if err != nil {
					report.err = err
					return
				}
				report.body = string(body)
				_, _ = fmt.Fprint(conn, "250 queued\r\n")
			case "QUIT":
				_, _ = fmt.Fprint(conn, "221 bye\r\n")
				return
			default:
				report.err = fmt.Errorf("unexpected fixture command: %s", command)
				return
			}
		}
	}()
	return provider, result
}

func TestSecureDelivery(t *testing.T) {
	for _, implicit := range []bool{false, true} {
		t.Run(fmt.Sprintf("implicit_tls_%t", implicit), func(t *testing.T) {
			provider, result := localProvider(
				t,
				serverOptions{
					implicitTLS: implicit,
					startTLS:    true,
					auth:        true,
				},
			)
			require.NoError(t, provider.SendCode(t.Context(), "user@example.test", "012345"))
			report := <-result
			require.NoError(t, report.err)
			require.True(t, report.tls.HandshakeComplete)
			require.GreaterOrEqual(t, report.tls.Version, uint16(tls.VersionTLS12))
			credentials := base64.StdEncoding.EncodeToString([]byte("\x00fixture-user\x00fixture-password"))
			require.Contains(t, report.encrypted, "AUTH PLAIN "+credentials)
			require.Contains(t, report.encrypted, "MAIL FROM:<sender@example.test>")
			require.Contains(t, report.encrypted, "RCPT TO:<user@example.test>")
			require.NotContains(t, strings.Join(report.plaintext, "\n"), "AUTH")
			require.NotContains(t, strings.Join(report.plaintext, "\n"), "MAIL")
			message, err := mail.ReadMessage(strings.NewReader(report.body))
			require.NoError(t, err)
			require.Equal(t, "Your ClimbLive verification code", message.Header.Get("Subject"))
			require.Equal(t, "<user@example.test>", message.Header.Get("To"))
			require.NotEmpty(t, message.Header.Get("Date"))
			require.NotEmpty(t, message.Header.Get("Message-ID"))
			require.Equal(t, `"012345"; origin="https://climblive.app"`, message.Header.Get("OTP-Token"))
			require.Len(t, message.Header["Otp-Token"], 1)
			mediaType, params, err := mime.ParseMediaType(message.Header.Get("Content-Type"))
			require.NoError(t, err)
			require.Equal(t, "multipart/alternative", mediaType)
			parts := multipart.NewReader(message.Body, params["boundary"])
			for _, contentType := range []string{"text/plain; charset=utf-8", "text/html; charset=utf-8"} {
				part, err := parts.NextPart()
				require.NoError(t, err)
				require.Equal(t, contentType, part.Header.Get("Content-Type"))
				body, err := io.ReadAll(part)
				require.NoError(t, err)
				require.Contains(t, string(body), "012345")
				require.Contains(t, string(body), "10 minutes")
			}
			_, err = parts.NextPart()
			require.ErrorIs(t, err, io.EOF)
		})
	}
}

func TestDeliveryRejectsUntrustedOrWrongHostnameCertificate(t *testing.T) {
	for _, implicit := range []bool{false, true} {
		for _, wrongHostname := range []bool{false, true} {
			t.Run(fmt.Sprintf("implicit_%t_wrong_hostname_%t", implicit, wrongHostname), func(t *testing.T) {
				provider, result := localProvider(
					t,
					serverOptions{
						implicitTLS: implicit,
						startTLS:    true,
						auth:        true,
					},
				)
				if wrongHostname {
					provider.tlsConfig.ServerName = "wrong.example.test"
				} else {
					provider.tlsConfig.RootCAs = x509.NewCertPool()
				}
				require.ErrorIs(
					t,
					provider.SendCode(
						t.Context(),
						"user@example.test",
						"012345",
					),
					domain.ErrEmailDelivery,
				)
				report := <-result
				require.Empty(t, report.encrypted)
				require.Empty(t, report.body)
			})
		}
	}
}

func TestDeliveryRequiresTLSAndAuthentication(t *testing.T) {
	for _, test := range []struct {
		name    string
		options serverOptions
	}{
		{name: "no starttls", options: serverOptions{auth: true}},
		{
			name: "starttls rejected",
			options: serverOptions{
				startTLS: true,
				auth:     true,
				rejectAt: "STARTTLS",
			},
		},
		{name: "no auth", options: serverOptions{startTLS: true}},
		{name: "auth rejected", options: serverOptions{startTLS: true, auth: true, rejectAt: "AUTH"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			provider, result := localProvider(t, test.options)
			require.ErrorIs(
				t,
				provider.SendCode(
					t.Context(),
					"user@example.test",
					"012345",
				),
				domain.ErrEmailDelivery,
			)
			report := <-result
			require.Empty(t, report.body)
			require.NotContains(t, strings.Join(report.plaintext, "\n"), "AUTH")
			require.NotContains(t, strings.Join(report.encrypted, "\n"), "MAIL")
		})
	}
}

func TestDeliverySanitizesRelayFailuresAndLogs(t *testing.T) {
	var logs bytes.Buffer
	oldLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(oldLogger) })
	provider, result := localProvider(t, serverOptions{startTLS: true, auth: true, rejectAt: "RCPT"})
	err := provider.SendCode(t.Context(), "user@example.test", "012345")
	require.ErrorIs(t, err, domain.ErrEmailDelivery)
	<-result
	for _, secret := range []string{"fixture-password", "012345", "user@example.test", "reflected"} {
		require.NotContains(t, err.Error(), secret)
		require.NotContains(t, logs.String(), secret)
	}
	require.Contains(t, logs.String(), `"stage":"recipient"`)
}

func TestCancellationClosesBlockedTransport(t *testing.T) {
	for _, test := range []struct {
		name     string
		implicit bool
		stage    string
	}{
		{name: "tls handshake", implicit: true, stage: "greeting"},
		{name: "smtp greeting", stage: "greeting"},
		{name: "smtp command", stage: "RCPT"},
	} {
		t.Run(test.name, func(t *testing.T) {
			reached := make(chan struct{})
			provider, result := localProvider(
				t,
				serverOptions{
					implicitTLS: test.implicit,
					startTLS:    true,
					auth:        true,
					stallAt:     test.stage,
					reached:     reached,
				},
			)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			finished := make(chan error, 1)
			go func() { finished <- provider.SendCode(ctx, "user@example.test", "012345") }()
			<-reached
			cancel()
			require.ErrorIs(t, <-finished, context.Canceled)
			report := <-result
			require.NoError(t, report.err)
			require.Empty(t, report.body)
		})
	}
}

func TestExpiredContextDoesNotConnect(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		config := fixtureConfig()
		config.Host = "127.0.0.1"
		provider, err := New(config)
		require.NoError(t, err)
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		time.Sleep(time.Second + time.Nanosecond)
		require.ErrorIs(
			t,
			provider.SendCode(
				ctx,
				"user@example.test",
				"012345",
			),
			context.DeadlineExceeded,
		)
	})
}
