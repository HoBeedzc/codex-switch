package ui

import (
	"fmt"

	"github.com/fatih/color"
)

// Common color functions used across the application
var (
	Green  = color.New(color.FgGreen).SprintFunc()
	Yellow = color.New(color.FgYellow).SprintFunc()
	Red    = color.New(color.FgRed).SprintFunc()
	Blue   = color.New(color.FgBlue).SprintFunc()
	Cyan   = color.New(color.FgCyan).SprintFunc()
)

// Success prints a message with green checkmark
func Success(message string) {
	fmt.Printf("%s %s\n", Green("✓"), message)
}

// Warning prints a message with yellow warning
func Warning(message string) {
	fmt.Printf("%s %s\n", Yellow("⚠"), message)
}

// Error prints a message with red x mark
func Error(message string) {
	fmt.Printf("%s %s\n", Red("✗"), message)
}

// Info prints a message with blue info mark
func Info(message string) {
	fmt.Printf("%s %s\n", Blue("ℹ"), message)
}
