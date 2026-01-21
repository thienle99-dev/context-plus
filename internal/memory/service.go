package memory

import (
	"context"
	"fmt"
	"time"

	"github.com/context-plus/server/internal/embeddings"
	"github.com/context-plus/server/internal/git"
	"github.com/context-plus/server/internal/store"
	"github.com/google/uuid"
)

type CheckpointService struct {
	store     *store.Store
	ingestor  *Ingestor
	processor *Processor
}

func NewCheckpointService(s *store.Store, ai *embeddings.OpenAIEmbedder, g *git.GitClient) *CheckpointService {
	return &CheckpointService{
		store:     s,
		ingestor:  NewIngestor(s, g),
		processor: NewProcessor(s, ai),
	}
}

func (s *CheckpointService) RunCheckpoint(ctx context.Context, projectID string, rootPath string, limit int) (string, error) {
	// 1. Ingest new commits
	commits, err := s.ingestor.IngestNewCommits(ctx, projectID, limit)
	if err != nil {
		return "", err
	}

	// 1b. Ingest artifacts (docs, workflows)
	artifacts, err := s.ingestor.IngestArtifacts(ctx, projectID, rootPath)
	if err != nil {
		return "", err
	}

	if len(commits) == 0 && len(artifacts) == 0 {
		return "Everything is up to date.", nil
	}

	// 2. Create session
	sessionID := uuid.New().String()
	err = s.store.CreateSession(ctx, store.MemorySession{
		ID:          sessionID,
		ProjectPath: rootPath,
		SessionName: "Auto-Checkpoint-" + time.Now().Format("2006-01-02"),
	})
	if err != nil {
		return "", fmt.Errorf("failed to create session: %w", err)
	}

	var saved []store.Observation

	// 3a. Process commits
	for _, commit := range commits {
		// Use ID as check for existing processing (we use hash as ID)
		// Note: p.Store.GetSession was used in handler erroneously for checking observations
		// Let's just try to process and let InsertObservation handle conflicts if any (though hashes are unique)

		diff, _ := s.ingestor.GetRawCommitMemory(commit.Hash)
		processed, err := s.processor.ProcessCommit(ctx, sessionID, commit, diff)
		if err == nil {
			saved = append(saved, *processed)
		}
	}

	// 3b. Process artifacts
	for _, art := range artifacts {
		processed, err := s.processor.ProcessArtifact(ctx, sessionID, art)
		if err == nil {
			saved = append(saved, *processed)
			// Update hash in kv
			key := fmt.Sprintf("artifact_hash_%s_%s", projectID, art.Path)
			s.store.SetMemory(ctx, key, art.Hash, "system")
		}
	}

	// 4. Sync history
	s.processor.SyncProjectHistory(rootPath, saved)

	// 5. Update last indexed commit
	if len(commits) > 0 {
		s.store.SetMemory(ctx, "last_indexed_commit_"+projectID, commits[0].Hash, "system")
	}

	return fmt.Sprintf("Checkpoint complete. Processed %d commits and %d artifacts into Session %s.", len(commits), len(artifacts), sessionID), nil
}
