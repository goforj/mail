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
	_ = mail.New(fake).Message().
		From("no-reply@example.com", "Example").
		To("alice@example.com", "Alice").
		Subject("Welcome").
		Text("hello world").
		Send(context.Background())
	fmt.Println(fake.SentCount())
	// 1
}
