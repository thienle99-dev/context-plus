package indexer

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/context-plus/server/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type MockEmbedder struct{}

func (m *MockEmbedder) Embed(text string) ([]float32, error) {
	return []float32{0.1, 0.2, 0.3}, nil
}

func (m *MockEmbedder) EmbedBatch(texts []string) ([][]float32, error) {
	var res [][]float32
	for range texts {
		res = append(res, []float32{0.1, 0.2, 0.3})
	}
	return res, nil
}

func setupTestIndexer(t *testing.T) (*Indexer, string) {
	// Create temp dir
	tmpDir, err := os.MkdirTemp("", "indexer_test")
	require.NoError(t, err)

	// Create request
	dbPath := filepath.Join(tmpDir, "test.db")
	s, err := store.NewStore(dbPath)
	require.NoError(t, err)

	embedder := &MockEmbedder{}
	cfg := DefaultConfig()
	cfg.WorkerCount = 2 // Low worker count for deterministic feeling

	idx := NewIndexer(s, tmpDir, embedder, cfg)
	return idx, tmpDir
}

func TestIndexer_Lifecycle(t *testing.T) {
	idx, tmpDir := setupTestIndexer(t)
	defer idx.Close()
	defer os.RemoveAll(tmpDir)

	ctx := context.Background()

	// 1. Create a file
	testFile := filepath.Join(tmpDir, "main.go")
	err := os.WriteFile(testFile, []byte("package main\nfunc main() {}"), 0644)
	require.NoError(t, err)

	// 2. Init index
	enqueued, _, err := idx.InitIndex(ctx, false)
	require.NoError(t, err)
	assert.Equal(t, 1, enqueued)

	// Wait for processing (async)
	time.Sleep(500 * time.Millisecond)

	// 3. Verify store
	files, err := idx.store.ListFiles(ctx)
	require.NoError(t, err)
	assert.Len(t, files, 1)
	assert.Equal(t, "main.go", files[0].Path)

	// 4. Update file
	err = os.WriteFile(testFile, []byte("package main\nfunc main() { println(\"hello\") }"), 0644)
	require.NoError(t, err)

	idx.UpdateFile(ctx, testFile)
	time.Sleep(500 * time.Millisecond)

	files, err = idx.store.ListFiles(ctx)
	require.NoError(t, err)
	assert.Len(t, files, 1)
	// Size check could verify update, or hash
}

func TestIndexer_Metrics(t *testing.T) {
	idx, tmpDir := setupTestIndexer(t)
	defer idx.Close()
	defer os.RemoveAll(tmpDir)

	// Manually trigger metric update via private method if possible, or just observe side effects
	// Since metrics are updated in worker, and worker is private, we depend on integration.

	testFile := filepath.Join(tmpDir, "test.ts")
	os.WriteFile(testFile, []byte("console.log('hi')"), 0644)

	idx.UpdateFile(context.Background(), testFile)
	time.Sleep(500 * time.Millisecond)

	m := idx.GetMetrics()
	assert.GreaterOrEqual(t, m.TotalIndexed, int64(1))
}
