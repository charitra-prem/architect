package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/chati/architect/internal/daemon"
	"github.com/spf13/cobra"
)

var daemonCmd = &cobra.Command{
	Use:   "daemon",
	Short: "Manage the Architect daemon",
	Long: `The daemon watches for file changes and provides real-time system state via IPC.

Subcommands:
  start  - Start the daemon in the background
  stop   - Stop the running daemon
  status - Check if the daemon is running`,
}

var daemonStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the Architect daemon",
	Long: `Starts the daemon which:
- Watches for file changes
- Provides real-time system state via Unix socket IPC
- Broadcasts file change events to connected clients`,
	RunE: runDaemonStart,
}

var daemonStopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the Architect daemon",
	RunE:  runDaemonStop,
}

var daemonStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check daemon status",
	RunE:  runDaemonStatus,
}

func init() {
	rootCmd.AddCommand(daemonCmd)
	daemonCmd.AddCommand(daemonStartCmd)
	daemonCmd.AddCommand(daemonStopCmd)
	daemonCmd.AddCommand(daemonStatusCmd)
}

func runDaemonStart(cmd *cobra.Command, args []string) error {
	// Get current directory
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get current directory: %w", err)
	}

	// Create daemon
	d, err := daemon.New(cwd)
	if err != nil {
		return err
	}

	// Start daemon
	if err := d.Start(); err != nil {
		return err
	}

	fmt.Println("✓ Daemon started")
	fmt.Println("\nDaemon is running in the foreground.")
	fmt.Println("Press Ctrl+C to stop.")
	fmt.Println("\nSocket: .architect/daemon.sock")

	// Wait for interrupt signal
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigCh
		fmt.Println("\n\nShutting down...")
		d.Stop()
	}()

	// Wait for daemon to finish
	d.Wait()

	fmt.Println("Daemon stopped")
	return nil
}

func runDaemonStop(cmd *cobra.Command, args []string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get current directory: %w", err)
	}

	// Read PID file
	pid, err := daemon.ReadPIDFile(cwd)
	if err != nil {
		return fmt.Errorf("daemon is not running (no PID file found)")
	}

	// Find process
	process, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("failed to find process: %w", err)
	}

	// Send SIGTERM
	if err := process.Signal(syscall.SIGTERM); err != nil {
		return fmt.Errorf("failed to stop daemon: %w", err)
	}

	fmt.Printf("✓ Stopped daemon (PID %d)\n", pid)
	return nil
}

func runDaemonStatus(cmd *cobra.Command, args []string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get current directory: %w", err)
	}

	// Read PID file
	pid, err := daemon.ReadPIDFile(cwd)
	if err != nil {
		fmt.Println("Daemon: not running")
		return nil
	}

	// Check if process exists
	process, err := os.FindProcess(pid)
	if err != nil {
		fmt.Println("Daemon: not running (stale PID file)")
		return nil
	}

	// Send signal 0 to check if process is alive
	err = process.Signal(syscall.Signal(0))
	if err != nil {
		fmt.Println("Daemon: not running (stale PID file)")
		return nil
	}

	fmt.Printf("Daemon: running (PID %d)\n", pid)
	fmt.Printf("Socket: .architect/daemon.sock\n")

	return nil
}
