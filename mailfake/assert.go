package mailfake

import (
	"testing"

	"goforj.dev/mail"
)

// RequireCount stops the test unless exactly want messages were accepted.
// @group Testing
func (m *Driver) RequireCount(t testing.TB, want int) {
	t.Helper()
	if got := m.SentCount(); got != want {
		t.Fatalf("mail: sent %d messages, want %d", got, want)
	}
}

// RequireSentTo checks for an exact To address, excluding Cc and Bcc.
// @group Testing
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
func (m *Driver) RequireSubject(t testing.TB, subject string) {
	t.Helper()
	m.require(t, "subject", func(msg mail.Message) bool { return msg.Subject == subject })
}

// RequireAttachment checks for an attachment with the given filename.
// @group Testing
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
