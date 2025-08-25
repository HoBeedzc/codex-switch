package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hobee/codex-switch/internal/config"
	"github.com/hobee/codex-switch/internal/exporter"
	"github.com/spf13/cobra"
)

var exportCmd = &cobra.Command{
	Use:   "export <profile-name> [output-file]",
	Short: "Export a profile to a file",
	Long:  `Export a profile configuration to a .cxs file for sharing or backup purposes.`,
	Args:  cobra.RangeArgs(1, 2),
	RunE:  runExport,
}

func init() {
	rootCmd.AddCommand(exportCmd)

	exportCmd.Flags().BoolP("include-secrets", "s", false, "Include sensitive data like API keys")
	exportCmd.Flags().StringP("format", "f", "cxs", "Export format (cxs, yaml)")
}

func runExport(cmd *cobra.Command, args []string) error {
	manager, err := config.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize config manager: %w", err)
	}

	if err := manager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize config directory: %w", err)
	}

	profileName := args[0]
	includeSecrets, _ := cmd.Flags().GetBool("include-secrets")
	format, _ := cmd.Flags().GetString("format")

	// Check if profile exists
	if !manager.ProfileExists(profileName) {
		return fmt.Errorf("profile '%s' does not exist", profileName)
	}

	// Load profile
	profile, err := manager.LoadProfile(profileName)
	if err != nil {
		return fmt.Errorf("failed to load profile '%s': %w", profileName, err)
	}

	// Determine output file
	var outputFile string
	if len(args) > 1 {
		outputFile = args[1]
	} else {
		ext := ".cxs"
		if format == "yaml" {
			ext = ".yaml"
		}
		outputFile = profileName + ext
	}

	// Ensure output file has correct extension
	if format == "cxs" && !strings.HasSuffix(outputFile, ".cxs") {
		outputFile += ".cxs"
	} else if format == "yaml" && !strings.HasSuffix(outputFile, ".yaml") {
		outputFile += ".yaml"
	}

	// Convert to absolute path if not already
	if !filepath.IsAbs(outputFile) {
		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("failed to get current directory: %w", err)
		}
		outputFile = filepath.Join(cwd, outputFile)
	}

	// Export the profile
	exp := exporter.New()
	if err := exp.ExportProfile(profile, outputFile, includeSecrets); err != nil {
		return fmt.Errorf("failed to export profile: %w", err)
	}

	fmt.Printf("Profile '%s' exported to '%s' successfully!\n", profileName, outputFile)

	return nil
}
