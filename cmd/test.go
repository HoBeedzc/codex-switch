package cmd

import (
	"fmt"
	"net/http"
	"time"

	"github.com/fatih/color"
	"github.com/hobee/codex-switch/internal/config"
	"github.com/hobee/codex-switch/internal/tester"
	"github.com/hobee/codex-switch/internal/ui"
	"github.com/spf13/cobra"
)

var testCmd = &cobra.Command{
	Use:   "test [profile-name]",
	Short: "Test a profile configuration",
	Long: `Test the configuration of a profile by making a test API call to verify connectivity and authentication.

If no profile name is provided, the command will enter interactive mode where you can choose to test a single profile or all profiles.

Examples:
  codex-switch test                    # Enter interactive mode
  codex-switch test my-profile         # Test specific profile
  codex-switch test --all              # Test all profiles
  codex-switch test --current          # Test the currently active profile
  codex-switch test --interact         # Force interactive mode
  codex-switch test --verbose          # Show detailed test results`,
	Args: cobra.MaximumNArgs(1),
	RunE: runTest,
}

func init() {
	rootCmd.AddCommand(testCmd)

	testCmd.Flags().BoolP("verbose", "v", false, "Show detailed test results")
	testCmd.Flags().Int("timeout", 30, "Request timeout in seconds")
	testCmd.Flags().BoolP("all", "a", false, "Test all profiles")
	testCmd.Flags().BoolP("current", "c", false, "Test the currently active profile")
	testCmd.Flags().BoolP("interact", "i", false, "Enter interactive mode for profile selection")
}

func runTest(cmd *cobra.Command, args []string) error {
	manager, err := config.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize config manager: %w", err)
	}

	if err := manager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize config directory: %w", err)
	}

	verbose, _ := cmd.Flags().GetBool("verbose")
	timeout, _ := cmd.Flags().GetInt("timeout")
	testAll, _ := cmd.Flags().GetBool("all")
	testCurrent, _ := cmd.Flags().GetBool("current")
	interact, _ := cmd.Flags().GetBool("interact")

	if testAll {
		return runTestAll(manager, verbose, timeout)
	}

	if testCurrent {
		return runTestCurrent(manager, verbose, timeout)
	}

	var profileName string

	// Enter interactive mode if no args provided or --interact flag is used
	if len(args) == 0 || interact {
		return runTestInteractive(manager, verbose, timeout)
	}

	profileName = args[0]

	// Check if profile exists
	if !manager.ProfileExists(profileName) {
		return fmt.Errorf("profile '%s' does not exist", profileName)
	}

	// Load profile
	profile, err := manager.LoadProfile(profileName)
	if err != nil {
		return fmt.Errorf("failed to load profile '%s': %w", profileName, err)
	}

	return testProfile(profile, verbose, time.Duration(timeout)*time.Second)
}

func runTestInteractive(manager *config.Manager, verbose bool, timeoutSecs int) error {
	profiles, err := manager.ListProfiles()
	if err != nil {
		return fmt.Errorf("failed to list profiles: %w", err)
	}

	if len(profiles) == 0 {
		fmt.Println("No profiles found. Use 'codex-switch new' to create your first profile.")
		return nil
	}

	// Add options for testing behavior
	options := []string{
		"Test a single profile",
		"Test all profiles",
	}

	selectedOption, err := ui.PromptForSelection("What would you like to test?", options, 0)
	if err != nil {
		return fmt.Errorf("failed to select option: %w", err)
	}

	timeout := time.Duration(timeoutSecs) * time.Second

	switch selectedOption {
	case "Test a single profile":
		// Get current profile to highlight it as default
		currentProfile, _ := manager.GetCurrentProfileName()

		profileNames := make([]string, len(profiles))
		defaultIndex := 0
		for i, profile := range profiles {
			profileNames[i] = profile.Name
			if profile.Name == currentProfile {
				defaultIndex = i
			}
		}

		selectedProfile, err := ui.PromptForSelection("Select profile to test", profileNames, defaultIndex)
		if err != nil {
			return fmt.Errorf("failed to select profile: %w", err)
		}

		// Load and test the selected profile
		profile, err := manager.LoadProfile(selectedProfile)
		if err != nil {
			return fmt.Errorf("failed to load profile '%s': %w", selectedProfile, err)
		}

		return testProfile(profile, verbose, timeout)

	case "Test all profiles":
		return runTestAll(manager, verbose, timeoutSecs)

	default:
		return fmt.Errorf("invalid option selected")
	}
}

func runTestAll(manager *config.Manager, verbose bool, timeoutSecs int) error {
	profiles, err := manager.ListProfiles()
	if err != nil {
		return fmt.Errorf("failed to list profiles: %w", err)
	}

	if len(profiles) == 0 {
		fmt.Println("No profiles found to test.")
		return nil
	}

	timeout := time.Duration(timeoutSecs) * time.Second
	successCount := 0

	fmt.Printf("Testing %d profiles...\n\n", len(profiles))

	for i, profile := range profiles {
		fmt.Printf("[%d/%d] Testing profile '%s'...\n", i+1, len(profiles), profile.Name)

		if err := testProfile(&profile, verbose, timeout); err != nil {
			red := color.New(color.FgRed).SprintFunc()
			fmt.Printf("❌ %s\n\n", red(err.Error()))
		} else {
			successCount++
			fmt.Println()
		}
	}

	fmt.Printf("Test Summary: %d/%d profiles passed\n", successCount, len(profiles))

	return nil
}

func testProfile(profile *config.Profile, verbose bool, timeout time.Duration) error {
	green := color.New(color.FgGreen).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()
	red := color.New(color.FgRed).SprintFunc()

	fmt.Printf("Testing profile: %s\n", profile.Name)

	// Basic validation
	if profile.Config.BaseURL == "" {
		return fmt.Errorf("base URL is not configured")
	}

	if profile.Config.APIKey == "" {
		fmt.Printf("⚠️  %s\n", yellow("API key is not configured - testing basic connectivity only"))
	}

	// Create tester
	t := tester.New(timeout)

	fmt.Print("  Connectivity: ")
	start := time.Now()

	result, err := t.TestConnectivity(&profile.Config)
	duration := time.Since(start)

	if err != nil {
		fmt.Printf("%s (%v)\n", red("FAILED"), err)
		return fmt.Errorf("connectivity test failed: %w", err)
	}

	fmt.Printf("%s (%v)\n", green("OK"), duration.Round(time.Millisecond))

	if verbose {
		fmt.Printf("    Status: %d\n", result.StatusCode)
		fmt.Printf("    Response time: %v\n", duration)

		if result.Headers != nil {
			if server := result.Headers.Get("Server"); server != "" {
				fmt.Printf("    Server: %s\n", server)
			}
		}
	}

	if profile.Config.APIKey != "" {
		fmt.Print("  Authentication: ")
		start = time.Now()

		authResult, err := t.TestAuthentication(&profile.Config)
		duration = time.Since(start)

		if err != nil {
			fmt.Printf("%s (%v)\n", red("FAILED"), err)
			return fmt.Errorf("authentication test failed: %w", err)
		}

		if authResult.StatusCode == http.StatusUnauthorized {
			fmt.Printf("%s (Invalid API key)\n", red("FAILED"))
			return fmt.Errorf("authentication failed: invalid API key")
		}

		fmt.Printf("%s (%v)\n", green("OK"), duration.Round(time.Millisecond))

		if verbose {
			fmt.Printf("    Status: %d\n", authResult.StatusCode)
			fmt.Printf("    Response time: %v\n", duration)
		}
	}

	if profile.Config.Model != "" {
		fmt.Print("  Model availability: ")
		start = time.Now()

		modelResult, err := t.TestModel(&profile.Config)
		duration = time.Since(start)

		if err != nil {
			fmt.Printf("%s (%v)\n", yellow("WARNING"), err)
			if verbose {
				fmt.Printf("    Model '%s' may not be available\n", profile.Config.Model)
			}
		} else {
			fmt.Printf("%s (%v)\n", green("OK"), duration.Round(time.Millisecond))

			if verbose {
				fmt.Printf("    Model: %s\n", profile.Config.Model)
				fmt.Printf("    Status: %d\n", modelResult.StatusCode)
			}
		}
	}

	fmt.Printf("✅ Profile '%s' test %s\n", profile.Name, green("PASSED"))

	return nil
}

func runTestCurrent(manager *config.Manager, verbose bool, timeoutSecs int) error {
	currentProfile, err := manager.GetCurrentProfileName()
	if err != nil {
		return fmt.Errorf("failed to get current profile: %w", err)
	}

	if currentProfile == "" {
		return fmt.Errorf("no profile is currently active")
	}

	fmt.Printf("Testing current active profile: %s\n", currentProfile)

	// Load the current profile
	profile, err := manager.LoadProfile(currentProfile)
	if err != nil {
		return fmt.Errorf("failed to load current profile '%s': %w", currentProfile, err)
	}

	return testProfile(profile, verbose, time.Duration(timeoutSecs)*time.Second)
}
