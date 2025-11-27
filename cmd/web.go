package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/HoBeedzc/codex-switch/internal/web"
	"github.com/spf13/cobra"
)

var webCmd = &cobra.Command{
	Use:   "web",
	Short: "Start web interface for configuration management",
	Long: `Start a local web server to manage Codex Switch profiles through a visual interface.
The web interface provides an intuitive way to create, edit, delete, and switch between profiles.`,
	RunE: runWebCommand,
}

var (
	webPort   int
	webHost   string
	noBrowser bool
	debugMode bool
	quietMode bool
)

func init() {
	rootCmd.AddCommand(webCmd)

	webCmd.Flags().IntVarP(&webPort, "port", "p", 13500, "Port to run web server on")
	webCmd.Flags().StringVarP(&webHost, "host", "H", "127.0.0.1", "Host to bind web server to")
	webCmd.Flags().BoolVarP(&noBrowser, "no-browser", "n", false, "Don't automatically open browser")
	webCmd.Flags().BoolVarP(&debugMode, "debug", "d", false, "Enable debug mode")
	webCmd.Flags().BoolVarP(&quietMode, "quiet", "q", false, "Suppress startup messages")
}

func runWebCommand(cmd *cobra.Command, args []string) error {
	// Setup manager
	manager, err := setupManager()
	if err != nil {
		return fmt.Errorf("failed to setup manager: %w", err)
	}

	// Create web server
	server, err := web.NewServer(manager, webHost, webPort, debugMode, Version)
	if err != nil {
		return fmt.Errorf("failed to create web server: %w", err)
	}

	// Setup graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	// Start server in goroutine
	serverErrors := make(chan error, 1)
	go func() {
		if !quietMode {
			fmt.Printf("🌐 Starting web server at http://%s:%d\n", webHost, webPort)
			fmt.Printf("📝 Web interface for Codex Switch profile management\n")
			fmt.Printf("⚡ Press Ctrl+C to stop\n\n")
		}

		if err := server.Start(); err != nil {
			serverErrors <- err
		}
	}()

	// Wait a moment for server to start, then open browser
	if !noBrowser {
		time.Sleep(500 * time.Millisecond)
		openBrowser(fmt.Sprintf("http://%s:%d", webHost, webPort), quietMode)
	}

	// Wait for shutdown signal or server error
	select {
	case <-stop:
		if !quietMode {
			fmt.Println("\n🔄 Shutting down web server...")
		}
		if err := server.Shutdown(); err != nil {
			return fmt.Errorf("failed to shutdown server: %w", err)
		}
		if !quietMode {
			fmt.Println("✅ Web server stopped")
		}
		return nil

	case err := <-serverErrors:
		return fmt.Errorf("web server error: %w", err)
	}
}

func openBrowser(url string, quiet bool) {
	var err error

	switch runtime.GOOS {
	case "linux":
		err = exec.Command("xdg-open", url).Start()
	case "windows":
		err = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		err = exec.Command("open", url).Start()
	default:
		if !quiet {
			fmt.Printf("📱 Please open your browser and navigate to: %s\n", url)
		}
		return
	}

	if err != nil && !quiet {
		fmt.Printf("⚠️  Could not open browser automatically. Please navigate to: %s\n", url)
	}
}
