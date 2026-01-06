package llm

import (
	"context"
	"fmt"
	"log"

	"github.com/ollama/ollama/api"
)

// llm client type
type Client struct {
	chatModel  string
	embedModel string
}

// create a new client
func New(chatModel, embedModel string) *Client {
	return &Client{
		chatModel:  chatModel,
		embedModel: embedModel,
	}
}

// send prompt to llm and print the response
// prints tokens stream on arrival
func (c *Client) Prompt(prompt string, ctx context.Context) {
	client, err := api.ClientFromEnvironment() //ollama client
	if err != nil {
		log.Fatal(err)
	}

	req := &api.GenerateRequest{
		Model:  c.chatModel,
		Prompt: prompt,
	}

	err = client.Generate(ctx, req, func(resp api.GenerateResponse) error {
		// print token immediately, no newline
		fmt.Print(resp.Response)
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println()
}

// send prompt to llm and returns response
func (c *Client) PromptReturn(prompt string, ctx context.Context) string {
	client, err := api.ClientFromEnvironment() // ollama client
	if err != nil {
		log.Fatal(err)
	}
	req := &api.GenerateRequest{
		Model:  c.chatModel,
		Prompt: prompt,
	}

	resp := ""
	err = client.Generate(ctx, req, func(r api.GenerateResponse) error {
		resp += r.Response
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	return resp
}

// generates and returns vector from text
func (c *Client) Embed(text string) ([]float32, error) {
	client, err := api.ClientFromEnvironment()
	if err != nil {
		return nil, fmt.Errorf("creating client: %w", err)
	}

	ctx := context.Background()

	// generate embedding
	req := &api.EmbedRequest{
		Model: c.embedModel,
		Input: text,
	}

	resp, err := client.Embed(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("embedding: %w", err)
	}
	if len(resp.Embeddings) == 0 {
		return nil, fmt.Errorf("no embeddings returned")
	}

	// convert to float
	embedding := make([]float32, len(resp.Embeddings[0]))
	for i, v := range resp.Embeddings[0] {
		embedding[i] = float32(v)
	}
	return embedding, nil
}
