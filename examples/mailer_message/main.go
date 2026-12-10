package main

import (
	"context"
	"fmt"
	"goforj.dev/mail"
	"goforj.dev/mail/mailfake"
)

// main keeps this example executable so API drift fails during compilation.
func main() {
	fake := mailfake.New()
	mailer := mail.New(fake, mail.WithDefaultFrom("no-reply@example.com", "Example"))
	_ = mailer.Message().
		To("alice@example.com", "Alice").
		Subject("Welcome").
		Text("hello world").
		Send(context.Background())
	fmt.Println(fake.SentCount())
	// 1
}
