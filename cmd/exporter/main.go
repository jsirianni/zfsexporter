package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"example.com/zfsexporter/zfs"
)

func main() {
	fmt.Println("Hello, World!")
	fmt.Println("ZFS Exporter starting...")

	// Basic configuration check
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Println("zfsexporter v1.0.0")
		os.Exit(0)
	}

	// Test the ZFS package
	api, err := zfs.New()
	if err != nil {
		log.Printf("Failed to initialize ZFS API: %v", err)
		return
	}

	ctx := context.Background()
	names, err := api.ListDatasets(ctx)
	if err != nil {
		log.Printf("Failed to list datasets: %v", err)
		return
	}

	fmt.Printf("Found %d datasets:\n", len(names))
	for _, name := range names {
		fmt.Printf("  - %s\n", name)
	}

	log.Println("ZFS Exporter initialized successfully")
}
