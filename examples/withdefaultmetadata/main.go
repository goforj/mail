package main

import (
	"fmt"
	"goforj.dev/mail"
	"goforj.dev/mail/mailfake"
)

// main keeps this example executable so API drift fails during compilation.
func main() {
	msg, _ := mail.New(
		mailfake.New(),
		mail.WithDefaultFrom("no-reply@example.com", "Example"),
		mail.WithDefaultMetadata("tenant_id", "tenant_123"),
	).Message().
		To("alice@example.com", "Alice").
		Subject("Welcome").
		Text("hello world").
		Build()
	fmt.Println(msg.Metadata["tenant_id"])
	// tenant_123
}
