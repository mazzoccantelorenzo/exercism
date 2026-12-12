package techpalace

import (
	"fmt"
	"strings"
)

// WelcomeMessage returns a welcome message for the customer.
func WelcomeMessage(customer string) string {
	return fmt.Sprintf("Welcome to the Tech Palace, %s", strings.ToUpper(customer))
}

// AddBorder adds a border to a welcome message.
func AddBorder(welcomeMsg string, numStarsPerLine int) string {
	text := fmt.Sprint(
		fmt.Sprint(strings.Repeat("*", numStarsPerLine), "\n"),
		welcomeMsg+"\n",
		strings.Repeat("*", numStarsPerLine),
	)
	return text
}

// CleanupMessage cleans up an old marketing message.
func CleanupMessage(oldMsg string) string {
	var text string = strings.ReplaceAll(oldMsg, "*", "")
	text = strings.ReplaceAll(text, "\n", "")
	text = strings.TrimLeft(text, " ")
	text = strings.TrimRight(text, " ")

	return text
}
