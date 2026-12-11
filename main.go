package main

import (
	"demae-con/internal/container"
	"demae-con/internal/image"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: demae-con run <image> <command> [args...]")
		return
	}

	switch os.Args[1] {
	case "run":
		if len(os.Args) < 4 {
			fmt.Println("Usage: demae-con run <image> <command> [args...]")
			return
		}
		imageName := os.Args[2]
		command := os.Args[3:]
		if err := container.Run(imageName, command); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

	case "child":
		if err := container.Child(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "Child Error: %v\n", err)
			os.Exit(1)
		}

	case "import":
		// usage: demae-con import <source_dir> <image_name>
		if len(os.Args) < 4 {
			fmt.Println("Usage: demae-con import <source_dir> <image_name>")
			return
		}
		sourceDir := os.Args[2]
		imageName := os.Args[3]
		if err := image.SaveImage(sourceDir, imageName); err != nil {
			fmt.Fprintf(os.Stderr, "Import Error: %v\n", err)
			os.Exit(1)
		}

	case "images":
		if err := image.ListImages(); err != nil {
			fmt.Fprintf(os.Stderr, "List Images Error: %v\n", err)
			os.Exit(1)
		}

	case "containers":
		if err := container.ListContainers(); err != nil {
			fmt.Fprintf(os.Stderr, "List Containers Error: %v\n", err)
			os.Exit(1)
		}

	// case "con", "container":
	// 	if err := container.ListContainers(); err != nil {
	// 		fmt.Fprintf(os.Stderr, "List Containers Error: %v\n", err)
	// 		os.Exit(1)
	// 	}
		
	default:
		fmt.Println("Unknown command:", os.Args[1])
		fmt.Println("Usage: demae-con run <command> [args...]")
		os.Exit(1)
	}
}