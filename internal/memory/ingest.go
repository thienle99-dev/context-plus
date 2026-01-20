package memory

import (
	"context"
	"fmt"

	"crypto/sha256"
	"os"
	"path/filepath"
	"strings"

	"github.com/context-plus/server/internal/git"
	"github.com/context-plus/server/internal/store"
)

type ArtifactInfo struct {
	Path    string
	Content string
	Hash    string
}

type Ingestor struct {
	store *store.Store
	git   *git.GitClient
}

func NewIngestor(s *store.Store, g *git.GitClient) *Ingestor {
	return &Ingestor{store: s, git: g}
}

func (i *Ingestor) IngestNewCommits(ctx context.Context, projectID string, limit int) ([]git.CommitInfo, error) {
	// 1. Get last indexed commit from store
	lastCommitKey := fmt.Sprintf("last_indexed_commit_%s", projectID)
	lastEntry, err := i.store.GetMemory(ctx, lastCommitKey)
	lastHash := ""
	if err == nil && lastEntry != nil {
		lastHash = lastEntry.Value
	}

	// 2. Poll git for new commits
	commits, err := i.git.GetCommitsSince(lastHash, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get commits: %w", err)
	}

	if len(commits) == 0 {
		return nil, nil
	}

	// 3. Process each commit (Wait, Phase 3 handles LLM, Phase 2 handles raw capture)
	// For Phase 2, we just return them or store them as 'raw' observations if preferred.
	// Actually, Phase 3 is where the "Brain" lives. Phase 2 is the "Eye".

	return commits, nil
}

func (i *Ingestor) GetRawCommitMemory(hash string) (string, error) {
	return i.git.GetCommitDiff(hash)
}

func (i *Ingestor) IngestArtifacts(ctx context.Context, projectID string, projectPath string) ([]ArtifactInfo, error) {
	var artifacts []ArtifactInfo
	dirs := []string{"docs", ".agent/workflows", ".agent/notes"}

	for _, d := range dirs {
		dirPath := filepath.Join(projectPath, d)
		if _, err := os.Stat(dirPath); os.IsNotExist(err) {
			continue
		}

		err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() || !strings.HasSuffix(path, ".md") {
				return nil
			}

			content, err := os.ReadFile(path)
			if err != nil {
				return nil
			}

			relPath, _ := filepath.Rel(projectPath, path)
			hash := fmt.Sprintf("%x", sha256.Sum256(content))

			// Check if changed
			key := fmt.Sprintf("artifact_hash_%s_%s", projectID, relPath)
			lastEntry, _ := i.store.GetMemory(ctx, key)
			if lastEntry != nil && lastEntry.Value == hash {
				return nil
			}

			artifacts = append(artifacts, ArtifactInfo{
				Path:    relPath,
				Content: string(content),
				Hash:    hash,
			})
			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	return artifacts, nil
}
