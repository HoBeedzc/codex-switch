package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/hobee/codex-switch/internal/config"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize configuration directory",
	Long:  `Initialize the Codex Switch configuration directory structure in your home directory.`,
	RunE:  runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) error {
	manager, err := config.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize config manager: %w", err)
	}

	if err := manager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize config directory: %w", err)
	}

	green := color.New(color.FgGreen).SprintFunc()
	fmt.Printf("Configuration directory initialized at: %s %s\n",
		manager.GetConfigDir(), green("✓"))

	fmt.Println("\nDirectory structure:")
	fmt.Printf("  %s/\n", manager.GetConfigDir())
	fmt.Printf("  ├── profiles/     # Profile configurations\n")
	fmt.Printf("  ├── templates/    # Configuration templates\n")
	fmt.Printf("  ├── backups/      # Profile backups\n")
	fmt.Printf("  ├── state.yaml    # Current state\n")
	fmt.Printf("  └── history.yaml  # Command history\n")

	fmt.Println("\nNext steps:")
	fmt.Println("1. Create your first profile: codex-switch new")
	fmt.Println("2. Set it as active: codex-switch use <profile-name>")
	fmt.Println("3. View your profiles: codex-switch list")

	return nil
}
