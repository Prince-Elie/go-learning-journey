package techpalace

import "strings"

// WelcomeMessage returns a welcome message for the customer.
func WelcomeMessage(customer string) string {
	return "Welcome to the Tech Palace, " + strings.ToUpper(customer)
}

// AddBorder adds a border to a welcome message.
func AddBorder(welcomeMsg string, numStarsPerLine int) string {
    x:= strings.Repeat("*", numStarsPerLine)
	return x + "\n" + welcomeMsg + "\n" + x
}

// CleanupMessage cleans up an old marketing message.
func CleanupMessage(oldMsg string) string {
	x := strings.ReplaceAll(oldMsg, "*", "")
    y := strings.TrimSpace(x)
    return y
}
