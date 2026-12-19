package main

import (
	"goforj.dev/mail"
	"goforj.dev/mail/mailfake"
	"testing"
)

// TestRequireMessage demonstrates the assertion with a real test runner.
func TestRequireMessage(t *testing.T) {
	outbox := mailfake.New()
	err := mail.New(outbox).Message().
		From("billing@example.com", "Billing").
		To("alice@example.com", "Alice").
		Subject("Your invoice").
		Text("Total due: $42").
		Send(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	outbox.RequireMessage(t, func(m mail.Message) bool {
		return m.Subject == "Your invoice" && len(m.To) == 1 && m.To[0].Email == "alice@example.com"
	})
}
