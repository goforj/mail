package main

import (
	"goforj.dev/mail"
	"goforj.dev/mail/mailfake"
	"testing"
)

// TestRequireSubject demonstrates the assertion with a real test runner.
func TestRequireSubject(t *testing.T) {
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
	outbox.RequireSubject(t, "Your invoice")
}
