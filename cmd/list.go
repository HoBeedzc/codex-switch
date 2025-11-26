package cmd

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/fatih/color"
	"github.com/HoBeedzc/codex-switch/internal/config"
	"github.com/HoBeedzc/codex-switch/internal/templates"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List all available profiles",
	Long:    `List all available Codex configuration profiles with their details.`,
	RunE:    runList,
}

func init() {
	rootCmd.AddCommand(listCmd)

	listCmd.Flags().BoolP("verbose", "v", false, "Show detailed information")
	listCmd.Flags().BoolP("current", "c", false, "Show only current profile")
	listCmd.Flags().BoolP("template", "t", false, "List templates instead of profiles")
}

func runList(cmd *cobra.Command, args []string) error {
	manager, err := config.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize config manager: %w", err)
	}

	if err := manager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize config directory: %w", err)
	}

	templateFlag, _ := cmd.Flags().GetBool("template")
	showCurrent, _ := cmd.Flags().GetBool("current")
	verbose, _ := cmd.Flags().GetBool("verbose")

	if templateFlag {
		return showAllTemplates(manager, verbose)
	}

	if showCurrent {
		return showCurrentProfile(manager, verbose)
	}

	return showAllProfiles(manager, verbose)
}

func showCurrentProfile(manager *config.Manager, verbose bool) error {
	currentProfileName, err := manager.GetCurrentProfileName()
	if err != nil {
		return fmt.Errorf("failed to get current profile: %w", err)
	}

	if currentProfileName == "" {
		yellow := color.New(color.FgYellow).SprintFunc()
		fmt.Printf("Current mode: %s\n", yellow("Empty Mode"))
		fmt.Println("OAuth login is enabled - no profile configurations are active")
		fmt.Println("Use 'codex-switch use <profile>' to switch to a profile")
		return nil
	}

	profile, err := manager.LoadProfile(currentProfileName)
	if err != nil {
		return fmt.Errorf("failed to load current profile: %w", err)
	}

	printProfile(profile, true, verbose)
	return nil
}

func showAllProfiles(manager *config.Manager, verbose bool) error {
	profiles, err := manager.ListProfiles()
	if err != nil {
		return fmt.Errorf("failed to list profiles: %w", err)
	}

	if len(profiles) == 0 {
		fmt.Println("No profiles found. Use 'codex-switch new' to create your first profile.")
		return nil
	}

	currentProfileName, _ := manager.GetCurrentProfileName()

	// Check if we're in empty mode
	isEmptyMode := currentProfileName == ""

	if isEmptyMode {
		yellow := color.New(color.FgYellow).SprintFunc()
		fmt.Printf("Current mode: %s (OAuth login enabled)\n\n", yellow("Empty Mode"))
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	defer w.Flush()

	if verbose {
		fmt.Fprintln(w, "NAME\tCURRENT\tDESCRIPTION\tCREATED\tUPDATED")
		fmt.Fprintln(w, "----\t-------\t-----------\t-------\t-------")
	} else {
		fmt.Fprintln(w, "NAME\tCURRENT\tDESCRIPTION")
		fmt.Fprintln(w, "----\t-------\t-----------")
	}

	for _, profile := range profiles {
		isCurrent := profile.Name == currentProfileName
		currentMark := ""
		if isCurrent {
			currentMark = "*"
		}

		description := profile.Description
		if len(description) > 40 {
			description = description[:37] + "..."
		}

		if verbose {
			created := profile.CreatedAt.Format("2006-01-02")
			updated := profile.UpdatedAt.Format("2006-01-02")
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
				profile.Name, currentMark, description, created, updated)
		} else {
			fmt.Fprintf(w, "%s\t%s\t%s\n",
				profile.Name, currentMark, description)
		}
	}

	return nil
}

func showAllTemplates(manager *config.Manager, verbose bool) error {
	tManager := templates.NewManager(manager.GetTemplatesDir())
	if err := tManager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize template manager: %w", err)
	}

	allTemplates, err := tManager.ListTemplates()
	if err != nil {
		return fmt.Errorf("failed to list templates: %w", err)
	}

	if len(allTemplates) == 0 {
		fmt.Println("No templates found.")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	defer w.Flush()

	if verbose {
		fmt.Fprintln(w, "NAME\tTYPE\tDESCRIPTION\tMODEL\tTAGS")
		fmt.Fprintln(w, "----\t----\t-----------\t-----\t----")
	} else {
		fmt.Fprintln(w, "NAME\tTYPE\tDESCRIPTION")
		fmt.Fprintln(w, "----\t----\t-----------")
	}

	for _, t := range allTemplates {
		ttype := "custom"
		if tManager.IsBuiltinTemplate(t.Name) {
			ttype = "built-in"
		}

		desc := t.Description
		if len(desc) > 40 {
			desc = desc[:37] + "..."
		}

		if verbose {
			model := t.Config.Model
			tags := ""
			if len(t.Tags) > 0 {
				tags = strings.Join(t.Tags, ",")
			}
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", t.Name, ttype, desc, model, tags)
		} else {
			fmt.Fprintf(w, "%s\t%s\t%s\n", t.Name, ttype, desc)
		}
	}

	return nil
}

func maskAPIKey(apiKey string) string {
	if apiKey == "" {
		return "(not set)"
	}
	if len(apiKey) <= 8 {
		return "****"
	}
	return apiKey[:4] + "****" + apiKey[len(apiKey)-4:]
}

func printProfile(profile *config.Profile, isCurrent bool, verbose bool) {
	green := color.New(color.FgGreen).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()
	blue := color.New(color.FgBlue).SprintFunc()
	gray := color.New(color.FgHiBlack).SprintFunc()

	fmt.Printf("Profile: %s", blue(profile.Name))
	if isCurrent {
		fmt.Printf(" %s", green("(current)"))
	}
	fmt.Println()

	if profile.Description != "" {
		fmt.Printf("Description: %s\n", profile.Description)
	}

	if verbose {
		fmt.Printf("Created: %s\n", profile.CreatedAt.Format("2006-01-02 15:04:05"))
		fmt.Printf("Updated: %s\n", profile.UpdatedAt.Format("2006-01-02 15:04:05"))

		if len(profile.Tags) > 0 {
			fmt.Printf("Tags: %s\n", yellow(fmt.Sprintf("%v", profile.Tags)))
		}
	}

	fmt.Println("\nConfiguration:")

	// API Key (masked)
	if profile.Config.APIKey != "" {
		fmt.Printf("  API Key: %s\n", maskAPIKey(profile.Config.APIKey))
	} else {
		fmt.Printf("  API Key: %s\n", gray("(not set)"))
	}

	// Base URL
	if profile.Config.BaseURL != "" {
		fmt.Printf("  Base URL: %s\n", profile.Config.BaseURL)
	} else {
		fmt.Printf("  Base URL: %s\n", gray("(not set)"))
	}

	// Model
	if profile.Config.Model != "" {
		fmt.Printf("  Model: %s\n", profile.Config.Model)
	} else {
		fmt.Printf("  Model: %s\n", gray("(not set)"))
	}

	// Model Reasoning Effort (only show if set)
	if profile.Config.ModelReasoningEffort != "" {
		fmt.Printf("  Reasoning Effort: %s\n", profile.Config.ModelReasoningEffort)
	}

	// Disable Response Storage (only show if true)
	if profile.Config.DisableResponseStorage {
		fmt.Printf("  Disable Response Storage: %s\n", yellow("true"))
	}
}
