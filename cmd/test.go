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
	Long:  `Test the configuration of a profile by making a test API call to verify connectivity and authentication.`,
	Args:  cobra.MaximumNArgs(1),
	RunE:  runTest,
}

func init() {
	rootCmd.AddCommand(testCmd)
	
	testCmd.Flags().BoolP("verbose", "v", false, "Show detailed test results")
	testCmd.Flags().Int("timeout", 30, "Request timeout in seconds")
	testCmd.Flags().BoolP("all", "a", false, "Test all profiles")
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

	if testAll {
		return runTestAll(manager, verbose, timeout)
	}

	var profileName string

	if len(args) > 0 {
		profileName = args[0]
	} else {
		// Use current profile if no profile specified
		currentProfile, err := manager.GetCurrentProfileName()
		if err != nil {
			return fmt.Errorf("failed to get current profile: %w", err)
		}

		if currentProfile == "" {
			// Prompt for profile selection
			profiles, err := manager.ListProfiles()
			if err != nil {
				return fmt.Errorf("failed to list profiles: %w", err)
			}

			if len(profiles) == 0 {
				fmt.Println("No profiles found. Use 'codex-switch new' to create your first profile.")
				return nil
			}

			profileNames := make([]string, len(profiles))
			for i, profile := range profiles {
				profileNames[i] = profile.Name
			}

			selectedProfile, err := ui.PromptForSelection("Select profile to test", profileNames, 0)
			if err != nil {
				return fmt.Errorf("failed to select profile: %w", err)
			}

			profileName = selectedProfile
		} else {
			profileName = currentProfile
		}
	}

	// Check if profile exists
	if !manager.ProfileExists(profileName) {
		return fmt.Errorf("profile '%s' does not exist", profileName)
	}

	// Load profile
	profile, err := manager.LoadProfile(profileName)
	if err != nil {
		return fmt.Errorf("failed to load profile '%s': %w", profileName, err)
	}

	// Test the profile
	return testProfile(profile, verbose, time.Duration(timeout)*time.Second)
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

	// Test connectivity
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

	// Test authentication if API key is provided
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

	// Test model availability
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