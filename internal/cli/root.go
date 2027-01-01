package cli

import (
	"fmt"
	"os"
)

const (
	Name    = "Lunara"
	Version = "2.0.0-dev"
)

func Run() error {
	args := os.Args[1:]

	if len(args) == 0 {
		printHelp()
		return nil
	}

	switch args[0] {
	case "version", "--version", "-v":
		return version()
	case "info":
		return info()
	case "init":
		return initLunara()
	case "doctor":
		return doctor()
	case "config":
		return configCommand(args[1:])
	case "runtime":
		return runtimeCommand(args[1:])
	case "start":
		return startCommand(args[1:])
	case "stop":
		return stopCommand(args[1:])
	case "restart":
		return restartCommand(args[1:])
	case "status":
		return statusCommand()
	case "project":
		return projectCommand(args[1:])
	case "env":
		return envCommand(args[1:])
	case "help", "--help", "-h":
		printHelp()
		return nil

	default:
		return fmt.Errorf("unknown command: %s", args[0])
	}
}

func printHelp() {
	fmt.Printf(`Lunara %s

A modern local development environment for your terminal.

Usage:
  lunara <command>

Commands:
  init       Initialize Lunara environment
  info       Show system information
  doctor     Check Lunara environment
  config     Manage Lunara configuration
  runtime    Manage Lunara runtimes
  project    Manage projects and their local addresses
  start      Start a service
  stop       Stop a service
  restart    Restart a service
  status     Show which services are running
  env        Print shell code that adds runtimes to PATH
  version    Show Lunara version
  help       Show this help message

More commands are coming soon.
`, Version)
}
