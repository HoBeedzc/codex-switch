package ui

import (
	"fmt"

	"github.com/fatih/color"
)

var (
	Green  = color.New(color.FgGreen).SprintFunc()
	Yellow = color.New(color.FgYellow).SprintFunc()
	Red    = color.New(color.FgRed).SprintFunc()
	Blue   = color.New(color.FgBlue).SprintFunc()
	Cyan   = color.New(color.FgCyan).SprintFunc()
	Bold   = color.New(color.Bold).SprintFunc()
	Dim    = color.New(color.Faint).SprintFunc()
)

func Success(message string) {
	fmt.Printf("%s %s\n", Green("✓"), message)
}

func Warning(message string) {
	fmt.Printf("%s %s\n", Yellow("⚠"), message)
}

func Error(message string) {
	fmt.Printf("%s %s\n", Red("✗"), message)
}

func Info(message string) {
	fmt.Printf("%s %s\n", Blue("ℹ"), message)
}
