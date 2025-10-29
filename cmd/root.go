package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "codex-switch",
	Short: "A CLI tool for managing Codex configuration profiles",
	Long: `Codex Switch is a CLI tool that allows you to manage multiple Codex configuration 
profiles and switch between them effortlessly. Perfect for developers working with 
different projects or environments that require different Codex settings.`,
	Version: "1.0.14",
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.SetVersionTemplate(`{{printf "%s version %s\n" .Name .Version}}`)
}
