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
		os.Exit(1)
	}

	switch os.Args[1] {
	case "run":
		if len(os.Args) < 3 {
			fmt.Println("Usage: demae-con run <image> [<command> [args...]]")
			os.Exit(1)
		}
		imageName := os.Args[2]
		var command []string
		if len(os.Args) > 3 {
			command = os.Args[3:]
		}
		if err := container.Run(imageName, command); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

	case "start":
		if len(os.Args) < 3 {
			fmt.Println("Usage: demae-con start <container_id>")
			os.Exit(1)
		}
		containerID := os.Args[2]
		if err := container.StartContainer(containerID); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

	case "child":
		if len(os.Args) < 3 {
			fmt.Println("Usage: demae-con child <command> [args...]")
			os.Exit(1)
		}
		if err := container.Child(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "Child Error: %v\n", err)
			os.Exit(1)
		}

	case "import":
		// usage: demae-con import <source_dir> <image_name>
		if len(os.Args) < 4 {
			fmt.Println("Usage: demae-con import <source_dir> <image_name>")
			os.Exit(1)
		}
		sourceDir := os.Args[2]
		imageName := os.Args[3]
		if err := image.SaveImage(sourceDir, imageName); err != nil {
			fmt.Fprintf(os.Stderr, "Import Error: %v\n", err)
			os.Exit(1)
		}

	case "images":
		images, err := image.ListImages()
		if err != nil {
			fmt.Fprintf(os.Stderr, "List Images Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("IMAGES:")
		for _, img := range images {
			fmt.Printf("%s:%s    %s\n", img.Name, img.Tag, img.CreatedAt)
		}

	case "ps", "containers":
		containers, err := container.ListContainers()
		if err != nil {
			fmt.Fprintf(os.Stderr, "List Containers Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("CONTAINERS:")
		for _, c := range containers {
			fmt.Printf("%s\n", c.ID)
		}

	case "rm":
		if len(os.Args) < 3 {
			fmt.Println("Usage: demae-con rm <container_id>")
			os.Exit(1)
		}
		containerID := os.Args[2]
		if err := container.RemoveContainer(containerID); err != nil {
			fmt.Fprintf(os.Stderr, "Remove Container Error: %v\n", err)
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