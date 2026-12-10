package main

import (
	"fmt"
	"goforj.dev/mail"
)

// main keeps this example executable so API drift fails during compilation.
func main() {
	original := mail.Message{
		To:      []mail.Recipient{{Email: "alice@example.com", Name: "Alice"}},
		Subject: "Welcome",
		Text:    "hello world",
	}
	cloned := original.Clone()
	cloned.Subject = "Changed"
	fmt.Println(original.Subject)
	// Welcome
}
