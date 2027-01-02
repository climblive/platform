package emaildelivery

import (
	"bytes"
	"context"
	_ "embed"
	"html/template"
	"strings"
	texttemplate "text/template"
	"unicode"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
)

type Provider interface {
	SendCode(ctx context.Context, recipient, code string) error
}

type Message struct {
	Recipient string
	Subject   string
	Text      string
	HTML      string
	Code      string
}

//go:embed templates/code.txt
var codeText string

//go:embed templates/code.html
var codeHTML string

var textTemplate = texttemplate.Must(texttemplate.New("code").Parse(codeText))
var htmlTemplate = template.Must(template.New("code").Parse(codeHTML))

func Mailbox(value string) (string, error) {
	if strings.ContainsFunc(value, unicode.IsControl) {
		return "", errors.Wrap(domain.ErrInvalidData, 0)
	}
	return domain.NormalizeEmail(value)
}

func CodeMessage(recipient, code string) (Message, error) {
	address, err := Mailbox(recipient)
	if err != nil {
		return Message{}, err
	}
	if len(code) != 6 ||
		strings.ContainsFunc(code, func(c rune) bool { return c < '0' || c > '9' }) {
		return Message{}, errors.Wrap(domain.ErrInvalidData, 0)
	}
	var text, html bytes.Buffer
	data := struct{ Code string }{Code: code}
	if err := textTemplate.Execute(&text, data); err != nil {
		return Message{}, errors.Wrap(domain.ErrInvalidData, 0)
	}
	if err := htmlTemplate.Execute(&html, data); err != nil {
		return Message{}, errors.Wrap(domain.ErrInvalidData, 0)
	}
	return Message{
		Recipient: address,
		Subject:   "Your ClimbLive verification code",
		Text:      text.String(),
		HTML:      html.String(),
		Code:      code,
	}, nil
}
