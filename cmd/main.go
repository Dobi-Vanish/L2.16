package main

import (
	"L2.16/internal/downloader"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func main() {
	url := flag.String("url", "", "URL to mirror (required)")
	depth := flag.Int("depth", 1, "Recursion depth")
	outputDir := flag.String("output", "mirror", "Output directory")
	flag.Parse()

	if *url == "" {
		fmt.Println("Error: URL is required")
		flag.Usage()
		os.Exit(1)
	}

	if *depth < 1 {
		fmt.Println("Error: depth must be at least 1")
		os.Exit(1)
	}

	// Создаем выходную директорию
	err := os.MkdirAll(*outputDir, 0755)
	if err != nil {
		log.Fatalf("Failed to create output directory: %v", err)
	}

	absOutputDir, err := filepath.Abs(*outputDir)
	if err != nil {
		log.Fatalf("Failed to get absolute path: %v", err)
	}

	fmt.Printf("Starting mirror of %s (depth: %d) to %s\n", *url, *depth, absOutputDir)

	// Создаем загрузчик и запускаем процесс
	dl := downloader.NewDownloader(*depth, absOutputDir)
	err = dl.Start(*url)
	if err != nil {
		log.Fatalf("Mirroring failed: %v", err)
	}
	fmt.Printf("Mirroring completed successfully! Files saved to: %s\n", absOutputDir)
}
