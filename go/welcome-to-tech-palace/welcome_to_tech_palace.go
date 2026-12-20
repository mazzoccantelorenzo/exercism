package techpalace

import (
	"strings"
)

// WelcomeMessage returns a welcome message for the customer.
func WelcomeMessage(customer string) string {
	return "Welcome to the Tech Palace, " + strings.ToUpper(customer)
}

// AddBorder adds a border to a welcome message.
func AddBorder(welcomeMsg string, numStarsPerLine int) string {
	asteriskRow := strings.Repeat("*", numStarsPerLine)
	text := asteriskRow + "\n" + welcomeMsg + "\n" + asteriskRow
	return text
}

// CleanupMessage cleans up an old marketing message.
func CleanupMessage(oldMsg string) string {
	var text string = strings.ReplaceAll(oldMsg, "*", "")
	text = strings.ReplaceAll(text, "\n", "")
	text = strings.TrimSpace(text)
	return text
}
