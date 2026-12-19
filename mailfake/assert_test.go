package mailfake_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"goforj.dev/mail"
	"goforj.dev/mail/mailfake"
)

// diagnostic captures fatal calls without terminating the enclosing test.
type diagnostic struct {
	testing.TB
	text string
}

// Fatalf records the diagnostic for privacy checks.
func (d *diagnostic) Fatalf(format string, args ...any) { d.text = fmt.Sprintf(format, args...) }

// TestAcceptedMessages checks the actual mailer with failed and accepted sends.
func TestAcceptedMessages(t *testing.T) {
	outbox := mailfake.New()
	sender := mail.New(outbox)
	message := mail.Message{
		From:        &mail.Recipient{Email: "billing@example.com"},
		To:          []mail.Recipient{{Email: "owner@example.com"}},
		Cc:          []mail.Recipient{{Email: "private@example.com"}},
		Bcc:         []mail.Recipient{{Email: "hidden@example.com"}},
		Subject:     "Invoice",
		Text:        "Ready",
		Attachments: []mail.Attachment{mail.AttachmentFromBytes("bill.txt", "text/plain", []byte("paid"))},
	}
	offline := errors.New("offline")
	outbox.SetError(offline)
	if err := sender.Send(t.Context(), message); !errors.Is(err, offline) {
		t.Fatal(err)
	}
	outbox.RequireCount(t, 0)
	outbox.SetError(nil)
	if err := sender.Send(t.Context(), message); err != nil {
		t.Fatal(err)
	}
	outbox.RequireCount(t, 1)
	outbox.RequireSubject(t, "Invoice")
	outbox.RequireSentTo(t, "owner@example.com")
	outbox.RequireAttachment(t, "bill.txt")
	outbox.RequireMessage(t, func(m mail.Message) bool {
		m.To[0].Email = ""
		return outbox.SentCount() == 1 && m.Subject == "Invoice"
	})
	outbox.RequireSentTo(t, "owner@example.com")
	for _, tc := range []struct {
		label string
		check func(testing.TB)
	}{
		{"sent 1 messages, want 2", func(t testing.TB) { outbox.RequireCount(t, 2) }},
		{"To address", func(t testing.TB) { outbox.RequireSentTo(t, "private@example.com") }},
		{"To address", func(t testing.TB) { outbox.RequireSentTo(t, "hidden@example.com") }},
		{"subject", func(t testing.TB) { outbox.RequireSubject(t, "private") }},
		{"attachment", func(t testing.TB) { outbox.RequireAttachment(t, "private") }},
		{"no matching message", func(t testing.TB) { outbox.RequireMessage(t, func(mail.Message) bool { return false }) }},
	} {
		d := &diagnostic{TB: t}
		tc.check(d)
		if !strings.Contains(d.text, tc.label) || strings.Contains(d.text, "private") || strings.Contains(d.text, "@") {
			t.Fatal(d.text)
		}
	}
}
