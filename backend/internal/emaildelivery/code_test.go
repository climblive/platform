package emaildelivery

import (
	"testing"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestCodeMessage(t *testing.T) {
	message, err := CodeMessage("LocalPart@EXAMPLE.TEST", "012345")
	require.NoError(t, err)
	require.Equal(t, "LocalPart@example.test", message.Recipient)
	require.Equal(t, "Your ClimbLive verification code", message.Subject)
	require.Equal(t, "012345", message.Code)
	for _, body := range []string{message.Text, message.HTML} {
		require.Contains(t, body, "012345")
		require.Contains(t, body, "10 minutes")
		require.Contains(t, body, "This code expires in 10 minutes. Never share this code with anyone.")
		require.Contains(t, body, "If you did not request")
		require.NotContains(t, body, message.Recipient)
	}
}

func TestCodeMessageRejectsInvalidInput(t *testing.T) {
	for _, test := range []struct{ name, recipient, code string }{
		{name: "short code", recipient: "user@example.test", code: "12345"},
		{name: "long code", recipient: "user@example.test", code: "1234567"},
		{name: "non-digit", recipient: "user@example.test", code: "12345a"},
		{name: "unicode", recipient: "user@example.test", code: "１２３４５６"},
		{name: "html", recipient: "user@example.test", code: "<code>"},
		{name: "code newline", recipient: "user@example.test", code: "1234\r\n"},
		{
			name:      "recipient injection",
			recipient: "user@example.test\r\nBcc: other@example.test",
			code:      "123456",
		},
		{name: "trailing newline", recipient: "user@example.test\n", code: "123456"},
		{name: "display name", recipient: "User <user@example.test>", code: "123456"},
		{name: "multiple recipients", recipient: "user@example.test,other@example.test", code: "123456"},
	} {
		t.Run(test.name, func(t *testing.T) {
			message, err := CodeMessage(test.recipient, test.code)
			require.ErrorIs(t, err, domain.ErrInvalidData)
			require.Empty(t, message)
			require.NotContains(t, err.Error(), test.recipient)
			require.NotContains(t, err.Error(), test.code)
		})
	}
}
