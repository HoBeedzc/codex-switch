package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/manifoldco/promptui"
)

// PromptForString prompts the user for a string input
func PromptForString(label, defaultValue string) (string, error) {
	prompt := promptui.Prompt{
		Label:   label,
		Default: defaultValue,
	}

	result, err := prompt.Run()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(result), nil
}

// PromptForInt prompts the user for an integer input
func PromptForInt(label string, defaultValue, min, max int) (int, error) {
	validate := func(input string) error {
		if input == "" && defaultValue != 0 {
			return nil // Use default
		}

		value, err := strconv.Atoi(input)
		if err != nil {
			return fmt.Errorf("invalid number")
		}

		if value < min || value > max {
			return fmt.Errorf("value must be between %d and %d", min, max)
		}

		return nil
	}

	prompt := promptui.Prompt{
		Label:    label,
		Default:  fmt.Sprintf("%d", defaultValue),
		Validate: validate,
	}

	result, err := prompt.Run()
	if err != nil {
		return 0, err
	}

	if strings.TrimSpace(result) == "" {
		return defaultValue, nil
	}

	return strconv.Atoi(result)
}

// PromptForFloat prompts the user for a float input
func PromptForFloat(label string, defaultValue, min, max float64) (float64, error) {
	validate := func(input string) error {
		if input == "" && defaultValue != 0 {
			return nil // Use default
		}

		value, err := strconv.ParseFloat(input, 64)
		if err != nil {
			return fmt.Errorf("invalid number")
		}

		if value < min || value > max {
			return fmt.Errorf("value must be between %.2f and %.2f", min, max)
		}

		return nil
	}

	prompt := promptui.Prompt{
		Label:    label,
		Default:  fmt.Sprintf("%.2f", defaultValue),
		Validate: validate,
	}

	result, err := prompt.Run()
	if err != nil {
		return 0, err
	}

	if strings.TrimSpace(result) == "" {
		return defaultValue, nil
	}

	return strconv.ParseFloat(result, 64)
}

// PromptForConfirmation prompts the user for a yes/no confirmation
func PromptForConfirmation(label string, defaultValue bool) (bool, error) {
	// Format the prompt to show default using standard CLI convention
	var promptLabel string
	if defaultValue {
		promptLabel = label + " (Y/n)"
	} else {
		promptLabel = label + " (y/N)"
	}

	prompt := promptui.Prompt{
		Label:     promptLabel,
		Default:   "", // Don't show default in input, just in prompt
		AllowEdit: true,
	}

	result, err := prompt.Run()
	if err != nil {
		return false, err
	}

	result = strings.ToLower(strings.TrimSpace(result))

	switch result {
	case "y", "yes", "true", "1":
		return true, nil
	case "n", "no", "false", "0":
		return false, nil
	case "":
		return defaultValue, nil
	default:
		return false, fmt.Errorf("invalid response: %s", result)
	}
}

// PromptForSelection prompts the user to select from a list of options
func PromptForSelection(label string, items []string, defaultIndex int) (string, error) {
	if len(items) == 0 {
		return "", fmt.Errorf("no items to select from")
	}

	if defaultIndex < 0 || defaultIndex >= len(items) {
		defaultIndex = 0
	}

	prompt := promptui.Select{
		Label:     label,
		Items:     items,
		CursorPos: defaultIndex,
	}

	_, result, err := prompt.Run()
	if err != nil {
		return "", err
	}

	return result, nil
}

// PromptForMultiSelection prompts the user to select multiple items from a list
func PromptForMultiSelection(label string, items []string) ([]string, error) {
	if len(items) == 0 {
		return []string{}, nil
	}

	var selected []string
	remaining := make([]string, len(items))
	copy(remaining, items)

	for len(remaining) > 0 {
		// Add option to finish selection
		options := append([]string{"[Done]"}, remaining...)

		prompt := promptui.Select{
			Label: fmt.Sprintf("%s (selected: %d)", label, len(selected)),
			Items: options,
		}

		_, result, err := prompt.Run()
		if err != nil {
			return nil, err
		}

		if result == "[Done]" {
			break
		}

		// Add to selected
		selected = append(selected, result)

		// Remove from remaining
		for i, item := range remaining {
			if item == result {
				remaining = append(remaining[:i], remaining[i+1:]...)
				break
			}
		}
	}

	return selected, nil
}
