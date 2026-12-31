package smtpdelivery

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"net/textproto"
	"strings"
	"time"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/emaildelivery"
	"github.com/go-errors/errors"
)

func (p *Provider) encode(message emaildelivery.Message) ([]byte, error) {
	var body bytes.Buffer
	parts := multipart.NewWriter(&body)
	from := mail.Address{Name: "ClimbLive", Address: p.config.From}
	to := mail.Address{Name: "", Address: message.Recipient}
	messageIDDomain := p.config.From[strings.LastIndexByte(p.config.From, '@')+1:]
	_, _ = fmt.Fprintf(&body, "From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMessage-ID: <%s@%s>\r\nOTP-Token: %q; origin=%q\r\nMIME-Version: 1.0\r\nContent-Type: multipart/alternative; boundary=%q\r\n\r\n",
		from.String(), to.String(), message.Subject, time.Now().UTC().Format(time.RFC1123Z), rand.Text(), messageIDDomain, message.Code, p.config.Origin, parts.Boundary())
	for _, part := range []struct{ contentType, content string }{
		{contentType: "text/plain; charset=utf-8", content: message.Text},
		{contentType: "text/html; charset=utf-8", content: message.HTML},
	} {
		writer, err := parts.CreatePart(textproto.MIMEHeader{
			"Content-Type":              {part.contentType},
			"Content-Transfer-Encoding": {"quoted-printable"},
		})
		if err != nil {
			return nil, errors.Wrap(domain.ErrEmailDelivery, 0)
		}
		encoded := quotedprintable.NewWriter(writer)
		if _, err := encoded.Write([]byte(part.content)); err != nil {
			return nil, errors.Wrap(domain.ErrEmailDelivery, 0)
		}
		if err := encoded.Close(); err != nil {
			return nil, errors.Wrap(domain.ErrEmailDelivery, 0)
		}
	}
	if err := parts.Close(); err != nil {
		return nil, errors.Wrap(domain.ErrEmailDelivery, 0)
	}
	return body.Bytes(), nil
}
