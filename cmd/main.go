package main

import (
	"log"
	"os"

	"github.com/btcthirst/files-worker/internal/creator"
	"github.com/btcthirst/files-worker/internal/mixer"
	"github.com/btcthirst/files-worker/internal/utils"
)

func main() {
	if err := utils.CreateIfNotExists("workdir"); err != nil {
		log.Fatalf("Failed to create workdir: %v", err)
	}
	//createFiles()
	mixFiles()
}

func createFiles() {
	configPath := "config.json"
	outputDir := "workdir"

	// Check if custom config path is provided
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}

	// Create and run the creator
	c, err := creator.NewCreator(configPath, outputDir)
	if err != nil {
		log.Fatalf("Failed to initialize creator: %v", err)
	}

	if err := c.Run(); err != nil {
		log.Fatalf("Failed to generate documents: %v", err)
	}

	log.Println("Document generation completed successfully!")
}

func mixFiles() {
	inputDir := "."
	outputDir := "workdir"

	// Create and run the mixer
	m := mixer.NewMixer(inputDir, outputDir)
	if err := m.Run(); err != nil {
		log.Fatalf("Failed to mix files: %v", err)
	}

	log.Println("File mixing completed successfully!")
}
