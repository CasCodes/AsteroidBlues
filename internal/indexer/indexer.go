package indexer

import (
	"asteroid-blues/internal/llm"
	"asteroid-blues/internal/store"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type Indexer struct {
	llm       *llm.Client
	store     *store.Store
	chunkSize int
}

func New(l *llm.Client, s *store.Store, chunkSize int) *Indexer {
	return &Indexer{
		llm:       l,
		store:     s,
		chunkSize: chunkSize,
	}
}

// index all text-based files in target directory.
// returns count of indexed chunks
func (idx *Indexer) IndexDirectory(ctx context.Context, dir string) (int, error) {
	totalChunks := 0
	totalFiles := 0

	// walk all files in target dir
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// skip directories
		if d.IsDir() {
			return nil
		}

		// only index text files
		ext := strings.ToLower(filepath.Ext(path))
		if !isTextFile(ext) {
			return nil
		}

		// Index this file
		chunks, err := idx.indexFile(ctx, path, dir)
		if err != nil {
			fmt.Printf("Warning: %s: %v\n", path, err)
			return nil // continue with other files
		}

		totalChunks += chunks
		totalFiles += 1
		fmt.Printf("\rProcessed files: [%d]", totalFiles)

		return nil
	})
	return totalChunks, err
}

// read, embed, and add single file
func (idx *Indexer) indexFile(ctx context.Context, path, baseDir string) (int, error) {
	fileInfo, err := os.Stat(path)
	if err != nil {
		return 0, err
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}

	text := string(content)
	if strings.TrimSpace(text) == "" {
		return 0, nil
	}

	// relative path for metadata
	relPath, _ := filepath.Rel(baseDir, path)

	// split and iterate over chunks
	chunks := idx.chunkText(text)
	for i, chunk := range chunks {
		id := generateID(relPath, i)

		// embed the chunk
		embedding, err := idx.llm.Embed(chunk)
		if err != nil {
			return i, fmt.Errorf("embedding: %w", err)
		}

		// create and add document
		doc := store.Document{
			ID:      id,
			Content: chunk,
			Metadata: store.Metadata{
				Source:       relPath,
				Chunk:        i,
				LastModified: fileInfo.ModTime().Format(time.RFC3339), // time as string
			},
		}

		if err := idx.store.Add(ctx, doc, embedding); err != nil {
			return i, fmt.Errorf("storing: %w", err)
		}
	}
	return len(chunks), nil
}

// breaks text into list of chunks
func (idx *Indexer) chunkText(text string) []string {
	if len(text) <= idx.chunkSize {
		return []string{text}
	}

	var chunks []string
	start := 0

	for start < len(text) {
		end := start + idx.chunkSize

		if end >= len(text) {
			chunks = append(chunks, strings.TrimSpace(text[start:]))
			break
		}

		// try to break at natural boundaries
		breakPoint := end
		if idx := strings.LastIndex(text[start:end], "\n\n"); idx > 0 {
			breakPoint = start + idx
		} else if idx := strings.LastIndex(text[start:end], ". "); idx > 0 {
			breakPoint = start + idx + 1
		} else if idx := strings.LastIndex(text[start:end], " "); idx > 0 {
			breakPoint = start + idx
		}

		chunk := strings.TrimSpace(text[start:breakPoint])
		if chunk != "" {
			chunks = append(chunks, chunk)
		}

		start = breakPoint
	}
	return chunks
}

// generates hashed id for chunk
func generateID(source string, index int) string {
	data := fmt.Sprintf("%s:%d", source, index)
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:8])
}

// check if file is string readable
func isTextFile(ext string) bool {
	switch ext {
	case ".md", ".txt", ".org", ".rst":
		return true
	}
	return false
}
