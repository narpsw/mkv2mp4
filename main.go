package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	// 1. Validate arguments
	if len(os.Args) < 2 {
		fmt.Println(`Usage: mkv2mp4 "path_to_video.mkv"`)
		os.Exit(1)
	}

	inputPath := os.Args[1]

	// 2. Resolve the absolute path (Best practice for external commands like ffmpeg)
	absInputPath, err := filepath.Abs(inputPath)
	if err != nil {
		fmt.Printf("Error resolving path: %v\n", err)
		os.Exit(1)
	}

	// 3. Validate input file exists
	if _, err := os.Stat(absInputPath); os.IsNotExist(err) {
		fmt.Printf("Error: File '%s' not found.\n", absInputPath)
		os.Exit(1)
	}

	// 4. Construct Output Filename
	// The output path logic must use the absolute path for consistency.
	ext := filepath.Ext(absInputPath)
	outputPath := strings.TrimSuffix(absInputPath, ext) + ".mp4"

	fmt.Printf("Converting: %s -> %s\n", filepath.Base(inputPath), filepath.Base(outputPath))

	// 5. Prepare the FFmpeg command
	// The key is that exec.Command accepts the file path as a single argument (absInputPath and outputPath),
	// which prevents the shell from breaking it up based on spaces.
	cmd := exec.Command("ffmpeg", "-i", absInputPath, "-c", "copy", "-map", "0", "-y", outputPath)

	// 6. Connect FFmpeg's output to the terminal
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// 7. Run the command
	if err := cmd.Run(); err != nil {
		fmt.Printf("\nError converting file: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\nSuccess! Conversion complete.")
}
