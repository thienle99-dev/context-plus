package memory

import (
	"fmt"

	"github.com/context-plus/server/internal/git"
	"github.com/context-plus/server/internal/store"
)

type Ingestor struct {
	store *store.Store
	git   *git.GitClient
}

func NewIngestor(s *store.Store, g *git.GitClient) *Ingestor {
	return &Ingestor{store: s, git: g}
}

func (i *Ingestor) IngestNewCommits(projectID string, limit int) ([]git.CommitInfo, error) {
	// 1. Get last indexed commit from store
	lastCommitKey := fmt.Sprintf("last_indexed_commit_%s", projectID)
	lastEntry, err := i.store.GetMemory(lastCommitKey)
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
	diff, err := i.git.GetCommitDiff(hash)
	if err != nil {
		return "", err
	}
	return diff, nil
}

// IngestArtifacts scans for markdown files in docs/ or .agent/ (Phase 2, part 2)
func (i *Ingestor) IngestArtifacts(projectPath string) error {
	// WIP: Implement file scanning logic
	return nil
}
