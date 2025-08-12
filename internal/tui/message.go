package tui

import (
	"fmt"
	"os"

	"github.com/logrusorgru/aurora/v4"
)

// PrinSuccess print a message as success
func PrintSuccess(format string, a ...any) {
	n := fmt.Sprintf(format, a...)
	fmt.Println("✅ ", aurora.Green(n))
}

// PrintError prints an error message with a ❌ icon and red color
func PrintError(format string, a ...any) {
	n := fmt.Sprintf(format, a...)
	fmt.Println("❌ ", aurora.Red(n))
}

// PrintFatal print an error fatal message
func PrintFatal(format string, a ...any) {
	PrintError(format, a...)
	os.Exit(1)
}

// PrintWarning prints a warning message with a ⚠️ icon and yellow color
func PrintWarning(format string, a ...any) {
	n := fmt.Sprintf(format, a...)
	fmt.Println("⚠️ ", aurora.Yellow(n))
}

// PrintInfo prints an info message with a ℹ️ icon and blue color
func PrintInfo(format string, a ...any) {
	n := fmt.Sprintf(format, a...)
	fmt.Println("ℹ️ ", aurora.Blue(n))
}

// PrintDebug prints a debug message with a 🐛 icon and cyan color
func PrintDebug(format string, a ...any) {
	n := fmt.Sprintf(format, a...)
	fmt.Println("🐛 ", aurora.Cyan(n))
}
