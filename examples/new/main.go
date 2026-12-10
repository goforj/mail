package main

import (
	"fmt"
	"goforj.dev/mail"
	"goforj.dev/mail/mailfake"
)

// main keeps this example executable so API drift fails during compilation.
func main() {
	fake := mailfake.New()
	mailer := mail.New(fake, mail.WithDefaultFrom("no-reply@example.com", "Example"))
	fmt.Println(mailer != nil)
	// true
}
