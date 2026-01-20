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
		fmt.Println("	(No config.json detected, loaded default config)")
	} else {
		fmt.Println("	(Loaded config.json)")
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
		fmt.Println("Rebuilding index from scratch...")

		err = store.Reset(ctx) // clear store
		if err := store.Reset(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "Reset error: %v\n", err)
			os.Exit(1)
		}

		// index files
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
	fmt.Println("\nWelcome to ASTEROID BLUES (type '/q' to exit)")
	fmt.Println("--------------------------------------")

	// read eval print loop (REPL)
	repl(client, ctx, store, conf)
}

// read eval print loop (REPL)
func repl(client *llm.Client, ctx context.Context, store *store.Store, conf *config.Config) {
	scanner := bufio.NewScanner(os.Stdin)

	useContext := true

	// chat loop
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
		if input == "/c" {
			useContext = !useContext
			if useContext {
				fmt.Println("Context: ON (using notes)")
			} else {
				fmt.Println("Context: OFF")
			}
			continue
		}
		if input == "/q" {
			fmt.Println("Goodbye!")
			break
		}

		// query the LLM
		prompt, err := contextPrompt(input, useContext, ctx, client, store, conf)
		if err != nil {
			fmt.Fprintf(os.Stderr, "An error occured during prompt generation: %v\n", err)
		}

		fmt.Println() // empty line before response
		client.Prompt(prompt, ctx)
	}

	// handle scanner errors
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
	}
}

// build prompt based on user input query
// if useContext, it queries the vector store
func contextPrompt(input string, useContext bool, ctx context.Context, client *llm.Client, store *store.Store, conf *config.Config) (string, error) {
	var prompt string
	// check if user has activated context
	if useContext {
		fmt.Println("\nLooking for context...")
		// let the llm generate an optimized query for vector search
		searchPrompt := fmt.Sprintf(
			`I want to fetch related documents to the given user input.
            Write an short but optimized query for a vector store in order to retrieve related documents to the users request.

			Return only a single sentence that I can directly pass into the vector store as a query.
			Focus on containing lots of keywords that may appear in documents that could interest the user.
			Do not include any placeholders or additionaly instructions in the returned sentence.

            USER'S INPUT:
            %s`, input,
		)
		searchQuery := client.PromptReturn(searchPrompt, ctx)
		fmt.Printf("Search Query: %s\n\n", searchQuery)

		// embed search query
		queryEmbed, err := client.Embed(searchQuery)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return "", err
		}

		// search context
		results, err := store.Search(ctx, queryEmbed, conf.NContextDocuments)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return "", err
		}
		var chunks []string
		var sources []string
		for _, r := range results {
			chunks = append(chunks, r.Content)
			sources = append(sources, r.Metadata.Source)
		}
		context := strings.Join(chunks, "\n\n---\n\n")
		fmt.Println("Retrieved context from:")
		for _, s := range sources {
			fmt.Printf(" |- %s\n", s)
		}

		// combine prompt
		prompt = fmt.Sprintf(`
			Answer based on these notes and actively refer to them in your response if meaningful. 
			If the notes don't help, ignore say so.

			NOTES:
			%s

			USER QUERY: %s`,
			context, input)
	} else {
		prompt = input
	}

	return prompt, nil
}
