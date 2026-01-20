package store

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	chromem "github.com/philippgille/chromem-go"
)

// wrapper for ChomemDB
type Store struct {
	db         *chromem.DB
	collection *chromem.Collection
}

type Metadata struct {
	Source       string
	Chunk        int
	LastModified string
}

// text and metadata
type Document struct {
	ID       string
	Content  string   // actual text
	Metadata Metadata // gets converted to map[string]string
}

// result of vector store
type SearchResult struct {
	Document
	Score float32 // cosine sim
}

// creates a new vector store at path.
// Returns pointer or error
func New(persistPath string) (*Store, error) {
	// create new directory if not exists
	if err := os.MkdirAll(persistPath, 0755); err != nil {
		return nil, fmt.Errorf("creating directory: %w", err)
	}

	// load db or create if not exists
	db, err := chromem.NewPersistentDB(persistPath, false)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}
	fmt.Printf("Using vector store at %s\n", persistPath)

	// load or create collection for notes
	collection, err := db.GetOrCreateCollection("notes", nil, nil)
	if err != nil {
		return nil, fmt.Errorf("creating collection: %w", err)
	}

	return &Store{
		db:         db,
		collection: collection,
	}, nil
}

// deletes existing store and recreates empty notes collection
func (s *Store) Reset(ctx context.Context) error {
	// delete all collections and persisted data
	if err := s.db.Reset(); err != nil {
		return fmt.Errorf("Error resetting database: %w", err)
	}

	// create fresh collection
	collection, err := s.db.GetOrCreateCollection("notes", nil, nil)
	if err != nil {
		return fmt.Errorf("Error creating collection: %w", err)
	}

	s.collection = collection
	return nil
}

// add an entry to the store's collection
func (s *Store) Add(ctx context.Context, doc Document, embedding []float32) error {
	chromemDoc := chromem.Document{
		ID:      doc.ID,
		Content: doc.Content,
		Metadata: map[string]string{
			"source":       doc.Metadata.Source,
			"chunk":        strconv.Itoa(doc.Metadata.Chunk),
			"lastModified": doc.Metadata.LastModified,
		},
		Embedding: embedding,
	}

	if err := s.collection.AddDocument(ctx, chromemDoc); err != nil {
		return fmt.Errorf("adding document: %w", err)
	}

	return nil
}

// find the most similar documents to query embedding
func (s *Store) Search(ctx context.Context, queryEmbedding []float32, nResults int) ([]SearchResult, error) {
	// query chromem
	results, err := s.collection.QueryEmbedding(ctx, queryEmbedding, nResults, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("searching: %w", err)
	}

	// convert to result type
	searchResults := make([]SearchResult, len(results))
	for i, r := range results {
		// convert map-type metadata to Metadata struct
		meta, err := MapToMetadata(r.Metadata)
		if err != nil {
			return nil, fmt.Errorf("parsing metadata for %s: %w", r.ID, err)
		}
		// wrap into SearchResult structs
		searchResults[i] = SearchResult{
			Document: Document{
				ID:       r.ID,
				Content:  r.Content,
				Metadata: meta,
			},
			Score: r.Similarity,
		}
	}

	return searchResults, nil
}

// returns number of documents stored
func (s *Store) Size() int {
	return s.collection.Count()
}

// returns the default storage location.
func DefaultPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".notes-assistant", "vectors")
}

// convert map[string]string to Metadata struct
func MapToMetadata(m map[string]string) (Metadata, error) {
	chunk, err := strconv.Atoi(m["chunk"])
	if err != nil {
		return Metadata{}, fmt.Errorf("invalid chunk: %w", err)
	}

	return Metadata{
		Source:       m["source"],
		Chunk:        chunk,
		LastModified: m["lastModified"],
	}, nil
}
