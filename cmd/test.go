package cmd

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/HoBeedzc/codex-switch/internal/config"
	"github.com/HoBeedzc/codex-switch/internal/tester"
	"github.com/HoBeedzc/codex-switch/internal/ui"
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
  codex-switch test --verbose          # Show detailed test results
  codex-switch test my-profile -r 3    # Test with 3 retry attempts on failure
  codex-switch test my-profile -r -1   # Test with infinite retry until success
  codex-switch test --all --retry 5    # Test all profiles with 5 retry attempts each`,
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
	testCmd.Flags().IntP("retry", "r", 0, "Number of retry attempts on failure (0: no retry, -1: infinite retry, >0: specific retry count)")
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
	retry, _ := cmd.Flags().GetInt("retry")

	if testAll {
		return runTestAll(manager, verbose, timeout, retry)
	}

	if testCurrent {
		return runTestCurrent(manager, verbose, timeout, retry)
	}

	var profileName string

	// Enter interactive mode if no args provided or --interact flag is used
	if len(args) == 0 || interact {
		return runTestInteractive(manager, verbose, timeout, retry)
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

	return testProfileWithRetry(profile, verbose, time.Duration(timeout)*time.Second, retry)
}

func runTestInteractive(manager *config.Manager, verbose bool, timeoutSecs int, retry int) error {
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

		return testProfileWithRetry(profile, verbose, timeout, retry)

	case "Test all profiles":
		return runTestAll(manager, verbose, timeoutSecs, retry)

	default:
		return fmt.Errorf("invalid option selected")
	}
}

func runTestAll(manager *config.Manager, verbose bool, timeoutSecs int, retry int) error {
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

		if err := testProfileWithRetry(&profile, verbose, timeout, retry); err != nil {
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

func testProfileWithRetry(profile *config.Profile, verbose bool, timeout time.Duration, retry int) error {
	yellow := color.New(color.FgYellow).SprintFunc()

	// If retry is 0 (default), no retry logic
	if retry == 0 {
		return testProfile(profile, verbose, timeout)
	}

	attempt := 0
	retryDelay := 2 * time.Second

	for {
		err := testProfile(profile, verbose, timeout)

		// Test passed, return success
		if err == nil {
			if attempt > 0 {
				fmt.Printf("✅ Test succeeded after %d retry attempt(s)\n", attempt)
			}
			return nil
		}

		// Test failed
		attempt++

		// Check if we should retry
		if retry > 0 && attempt > retry {
			// Reached max retry attempts
			fmt.Printf("⚠️  %s\n", yellow(fmt.Sprintf("Test failed after %d attempt(s)", attempt)))
			return err
		}

		// Retry (either infinite retry when retry=-1, or within limit)
		if retry < 0 {
			// Infinite retry
			fmt.Printf("⚠️  %s\n", yellow(fmt.Sprintf("Test failed (attempt %d), retrying in %v...", attempt, retryDelay)))
		} else {
			// Limited retry
			fmt.Printf("⚠️  %s\n", yellow(fmt.Sprintf("Test failed (attempt %d/%d), retrying in %v...", attempt, retry, retryDelay)))
		}

		time.Sleep(retryDelay)
		fmt.Println()
	}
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

	// Create tester
	t := tester.New(timeout)

	// Test connectivity and authentication together
	if profile.Config.APIKey != "" {
		// Test with authentication (includes connectivity check)
		fmt.Print("  Connectivity & Authentication: ")
		start := time.Now()

		authResult, err := t.TestAuthentication(&profile.Config)
		duration := time.Since(start)

		if err != nil {
			fmt.Printf("%s (%v)\n", red("FAILED"), err)
			return fmt.Errorf("connectivity/authentication test failed: %w", err)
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
	} else {
		// No API key, test basic connectivity only
		fmt.Printf("⚠️  %s\n", yellow("API key is not configured - testing basic connectivity only"))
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
	}

	if profile.Config.Model != "" {
		fmt.Print("  Model availability: ")
		start := time.Now()

		modelResult, err := t.TestModel(&profile.Config)
		duration := time.Since(start)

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

	// End-to-end test with codex CLI
	if profile.Config.APIKey != "" {
		fmt.Print("  End-to-end test: ")
		start := time.Now()

		e2eResult, err := t.TestEndToEnd(&profile.Config, verbose)
		duration := time.Since(start)

		if err != nil {
			// If codex CLI not found, show warning instead of failing
			if strings.Contains(err.Error(), "codex CLI not found") {
				fmt.Printf("%s (codex CLI not found in PATH)\n", yellow("SKIPPED"))
			} else {
				fmt.Printf("%s (%v)\n", red("FAILED"), err)
				return fmt.Errorf("end-to-end test failed: %w", err)
			}
		} else {
			fmt.Printf("%s (%v)\n", green("OK"), duration.Round(time.Millisecond))

			if verbose && e2eResult.Body != "" {
				// Show first line of response
				lines := strings.Split(strings.TrimSpace(e2eResult.Body), "\n")
				if len(lines) > 0 {
					fmt.Printf("    Response: %s\n", lines[0])
				}
			}
		}
	}

	fmt.Printf("✅ Profile '%s' test %s\n", profile.Name, green("PASSED"))

	return nil
}

func runTestCurrent(manager *config.Manager, verbose bool, timeoutSecs int, retry int) error {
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

	return testProfileWithRetry(profile, verbose, time.Duration(timeoutSecs)*time.Second, retry)
}
