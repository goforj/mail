package main

import (
	"fmt"
	"goforj.dev/mail"
	"goforj.dev/mail/mailfake"
)

// main keeps this example executable so API drift fails during compilation.
func main() {
	msg := mail.New(mailfake.New()).Message().
		To("alice@example.com", "Alice").
		Subject("Welcome").
		Text("hello world").
		Attach("report.txt", "text/plain", []byte("hello world")).
		Message()
	fmt.Println(msg.Attachments[0].Filename)
	// report.txt
}
