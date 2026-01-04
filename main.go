package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	// internal modules
	"asteroid-blues/config"
	"asteroid-blues/internal/indexer"
	"asteroid-blues/internal/llm"
	"asteroid-blues/internal/store"
)

func main() {
	// setup

	// check for -b or --build flag
	// only rebuild index if this is true
	rebuild := false
	for _, arg := range os.Args[1:] {
		if arg == "-b" || arg == "--build" {
			rebuild = true
		}
	}

	ctx := context.Background()

	// ollama models
	fmt.Println("Loading model...")
	conf, err := config.Load("config.json")
	if err != nil {
		conf = config.Default() // Fall back to defaults
	} else {
		fmt.Println("(config detected)")
	}

	client := llm.New(conf.ChatModel, conf.EmbedModel)

	// vector store
	fmt.Println("Setting up vector store...")
	store, err := store.New(conf.VectorStorePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Couldn't create store. Please check vector_store_path!")
		os.Exit(1)
	}

	if rebuild {
		fmt.Println("(Re)building index...")
		idxr := indexer.New(client, store, conf.ChunkSize)
		// index obsidian directory from config
		nIndexed, err := idxr.IndexDirectory(ctx, conf.ObsidianDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Indexing error: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Indexed %d chunks\n", nIndexed)
	} else {
		fmt.Printf("Loaded index (%d chunks)\n", store.Size())
	}

	// scan stdin for input
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("\nWelcome to ASTEROID BLUES (type '/q' to exit)")
	fmt.Println("--------------------------------------")

	// read eval print loop (REPL)
	for {
		fmt.Print("\n> ")
		// scanner waits for input, returns false on EOF/error
		if !scanner.Scan() {
			break
		}

		// get user input
		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}
		if input == "/q" {
			fmt.Println("Goodbye!")
			break
		}
		// Query the LLM
		fmt.Println() // Empty line before response
		client.Prompt(input)
	}

	// handle scanner errors
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
	}
}
