package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/fatih/color"
	"github.com/hobee/codex-switch/internal/config"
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
}

func runList(cmd *cobra.Command, args []string) error {
	manager, err := config.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize config manager: %w", err)
	}

	if err := manager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize config directory: %w", err)
	}

	showCurrent, _ := cmd.Flags().GetBool("current")
	verbose, _ := cmd.Flags().GetBool("verbose")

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
		fmt.Println("No profile is currently active")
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

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	defer w.Flush()

	if verbose {
		fmt.Fprintln(w, "NAME\tCURRENT\tDESCRIPTION\tMODEL\tCREATED\tUPDATED")
		fmt.Fprintln(w, "----\t-------\t-----------\t-----\t-------\t-------")
	} else {
		fmt.Fprintln(w, "NAME\tCURRENT\tDESCRIPTION\tMODEL")
		fmt.Fprintln(w, "----\t-------\t-----------\t-----")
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

		model := profile.Config.Model
		if model == "" {
			model = "-"
		}

		if verbose {
			created := profile.CreatedAt.Format("2006-01-02")
			updated := profile.UpdatedAt.Format("2006-01-02")
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n", 
				profile.Name, currentMark, description, model, created, updated)
		} else {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", 
				profile.Name, currentMark, description, model)
		}
	}

	return nil
}

func printProfile(profile *config.Profile, isCurrent bool, verbose bool) {
	green := color.New(color.FgGreen).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()
	blue := color.New(color.FgBlue).SprintFunc()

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

		fmt.Println("\nConfiguration:")
		if profile.Config.Model != "" {
			fmt.Printf("  Model: %s\n", profile.Config.Model)
		}
		if profile.Config.BaseURL != "" {
			fmt.Printf("  Base URL: %s\n", profile.Config.BaseURL)
		}
		if profile.Config.MaxTokens > 0 {
			fmt.Printf("  Max Tokens: %d\n", profile.Config.MaxTokens)
		}
		if profile.Config.Temperature > 0 {
			fmt.Printf("  Temperature: %.2f\n", profile.Config.Temperature)
		}
		if profile.Config.TopP > 0 {
			fmt.Printf("  Top P: %.2f\n", profile.Config.TopP)
		}
		if profile.Config.Timeout > 0 {
			fmt.Printf("  Timeout: %ds\n", profile.Config.Timeout)
		}
	}
}