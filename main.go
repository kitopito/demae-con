package main

import (
	"demae-con/internal/container"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: demae-con run <command> [args...]")
		return
	}

	switch os.Args[1] {
	case "run":
		if err := container.Run(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "child":
		if err := container.Child(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "Child Error: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Println("Unknown command:", os.Args[1])
		fmt.Println("Usage: demae-con run <command> [args...]")
		os.Exit(1)
	}
}