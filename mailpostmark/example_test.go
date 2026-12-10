package mailpostmark_test

import (
	"fmt"

	"goforj.dev/mail/mailpostmark"
)

// ExampleNew demonstrates constructing a Postmark driver from its configuration.
func ExampleNew() {
	driver, _ := mailpostmark.New(mailpostmark.Config{
		ServerToken: "pm_test_token",
	})

	fmt.Println(driver != nil)
	// Output: true
}
