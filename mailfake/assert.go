package mailfake

import (
	"testing"

	"goforj.dev/mail"
)

// RequireCount stops the test if the number of accepted messages differs from want.
// @group Testing
//
// Example: a rejected message does not count
//
//	outbox := mailfake.New()
//	offline := errors.New("offline")
//	outbox.SetError(offline)
//	err := mail.New(outbox).Message().
//		From("billing@example.com", "Billing").
//		To("alice@example.com", "Alice").
//		Subject("Your invoice").
//		Text("Total due: $42").
//		Send(t.Context())
//	if !errors.Is(err, offline) {
//		t.Fatalf("send = %v, want offline", err)
//	}
//	outbox.RequireCount(t, 0)
func (m *Driver) RequireCount(t testing.TB, want int) {
	t.Helper()
	if got := m.SentCount(); got != want {
		t.Fatalf("mail: sent %d messages, want %d", got, want)
	}
}

// RequireSentTo checks for an exact To address, excluding Cc and Bcc.
// @group Testing
//
// Example: check the direct recipient
//
//	outbox := mailfake.New()
//	err := mail.New(outbox).Message().
//		From("billing@example.com", "Billing").
//		To("alice@example.com", "Alice").
//		Subject("Your invoice").
//		Text("Total due: $42").
//		Send(t.Context())
//	if err != nil {
//		t.Fatal(err)
//	}
//	outbox.RequireSentTo(t, "alice@example.com")
func (m *Driver) RequireSentTo(t testing.TB, email string) {
	t.Helper()
	m.require(t, "To address", func(msg mail.Message) bool {
		for _, recipient := range msg.To {
			if recipient.Email == email {
				return true
			}
		}
		return false
	})
}

// RequireSubject checks for an exact subject without printing it.
// @group Testing
//
// Example: check the subject
//
//	outbox := mailfake.New()
//	err := mail.New(outbox).Message().
//		From("billing@example.com", "Billing").
//		To("alice@example.com", "Alice").
//		Subject("Your invoice").
//		Text("Total due: $42").
//		Send(t.Context())
//	if err != nil {
//		t.Fatal(err)
//	}
//	outbox.RequireSubject(t, "Your invoice")
func (m *Driver) RequireSubject(t testing.TB, subject string) {
	t.Helper()
	m.require(t, "subject", func(msg mail.Message) bool { return msg.Subject == subject })
}

// RequireAttachment checks for an attachment with the given filename.
// @group Testing
//
// Example: check the attached filename
//
//	outbox := mailfake.New()
//	err := mail.New(outbox).Message().
//		From("billing@example.com", "Billing").
//		To("alice@example.com", "Alice").
//		Subject("Your invoice").
//		Text("Total due: $42").
//		Attach("invoice.txt", "text/plain", []byte("Total due: $42")).
//		Send(t.Context())
//	if err != nil {
//		t.Fatal(err)
//	}
//	outbox.RequireAttachment(t, "invoice.txt")
func (m *Driver) RequireAttachment(t testing.TB, filename string) {
	t.Helper()
	m.require(t, "attachment", func(msg mail.Message) bool {
		for _, file := range msg.Attachments {
			if file.Filename == filename {
				return true
			}
		}
		return false
	})
}

// RequireMessage checks several properties on the same accepted message.
// The predicate runs on snapshots outside the driver lock.
// @group Testing
//
// Example: match the recipient and subject on one message
//
//	outbox := mailfake.New()
//	err := mail.New(outbox).Message().
//		From("billing@example.com", "Billing").
//		To("alice@example.com", "Alice").
//		Subject("Your invoice").
//		Text("Total due: $42").
//		Send(t.Context())
//	if err != nil {
//		t.Fatal(err)
//	}
//	outbox.RequireMessage(t, func(m mail.Message) bool {
//		return m.Subject == "Your invoice" && len(m.To) == 1 && m.To[0].Email == "alice@example.com"
//	})
func (m *Driver) RequireMessage(t testing.TB, matches func(mail.Message) bool) {
	t.Helper()
	m.require(t, "message", matches)
}

// require keeps addresses, subjects and attachments out of failure diagnostics.
func (m *Driver) require(t testing.TB, label string, matches func(mail.Message) bool) {
	t.Helper()
	messages := m.Messages()
	for _, msg := range messages {
		if matches(msg) {
			return
		}
	}
	t.Fatalf("mail: no matching %s in %d messages", label, len(messages))
}
