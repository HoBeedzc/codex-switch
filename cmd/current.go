package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/HoBeedzc/codex-switch/internal/config"
	"github.com/spf13/cobra"
)

var currentCmd = &cobra.Command{
	Use:     "current",
	Aliases: []string{"curr"},
	Short:   "Show current active profile",
	Long:    `Display the currently active Codex configuration profile.`,
	RunE:    runCurrent,
}

func init() {
	rootCmd.AddCommand(currentCmd)

	currentCmd.Flags().BoolP("verbose", "v", false, "Show detailed configuration")
	currentCmd.Flags().BoolP("name-only", "n", false, "Show only the profile name")
}

func runCurrent(cmd *cobra.Command, args []string) error {
	manager, err := config.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize config manager: %w", err)
	}

	if err := manager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize config directory: %w", err)
	}

	verbose, _ := cmd.Flags().GetBool("verbose")
	nameOnly, _ := cmd.Flags().GetBool("name-only")

	currentProfileName, err := manager.GetCurrentProfileName()
	if err != nil {
		return fmt.Errorf("failed to get current profile: %w", err)
	}

	if currentProfileName == "" {
		if nameOnly {
			fmt.Println("")
		} else {
			yellow := color.New(color.FgYellow).SprintFunc()
			fmt.Printf("No profile is currently active %s\n", yellow("⚠"))
			fmt.Println("Use 'codex-switch use <profile>' to activate a profile")
		}
		return nil
	}

	if nameOnly {
		fmt.Println(currentProfileName)
		return nil
	}

	profile, err := manager.LoadProfile(currentProfileName)
	if err != nil {
		return fmt.Errorf("failed to load current profile: %w", err)
	}

	printProfile(profile, true, verbose)

	return nil
}
