package main

import (
	"errors"
	"goforj.dev/mail"
	"goforj.dev/mail/mailfake"
	"testing"
)

// TestRequireCount demonstrates the assertion with a real test runner.
func TestRequireCount(t *testing.T) {
	outbox := mailfake.New()
	offline := errors.New("offline")
	outbox.SetError(offline)
	err := mail.New(outbox).Message().
		From("billing@example.com", "Billing").
		To("alice@example.com", "Alice").
		Subject("Your invoice").
		Text("Total due: $42").
		Send(t.Context())
	if !errors.Is(err, offline) {
		t.Fatalf("send = %v, want offline", err)
	}
	outbox.RequireCount(t, 0)
}
