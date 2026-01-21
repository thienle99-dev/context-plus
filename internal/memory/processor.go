package memory

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"os"
	"path/filepath"
	"time"

	"github.com/context-plus/server/internal/embeddings"
	"github.com/context-plus/server/internal/git"
	"github.com/context-plus/server/internal/store"
)

const ProjectHistoryFile = "PROJECT_HISTORY.md"

type Processor struct {
	store *store.Store
	ai    *embeddings.OpenAIEmbedder
}

func NewProcessor(s *store.Store, ai *embeddings.OpenAIEmbedder) *Processor {
	return &Processor{store: s, ai: ai}
}

type ProcessedObservation struct {
	Type      string   `json:"type"`
	Title     string   `json:"title"`
	Narrative string   `json:"narrative"`
	Tags      []string `json:"tags"`
}

func (p *Processor) ProcessCommit(ctx context.Context, sessionID string, commit git.CommitInfo, diff string) (*store.Observation, error) {
	// 1. Summarize diff using LLM
	prompt := fmt.Sprintf(`Analyze the following git commit and diff. 
Categorize the change as 'bugfix', 'decision', 'architecture', 'refactor', 'feature', or 'test'.
Provide a concise title, a narrative summary (3-5 sentences), and a few concept tags.

Commit: %s
Message: %s
Diff:
%s

Return ONLY a JSON object with keys: type, title, narrative, tags (array of strings).`, commit.Hash, commit.Message, diff)

	messages := []embeddings.ChatMessage{
		{Role: "system", Content: "You are an expert software architect summarizing developer activity."},
		{Role: "user", Content: prompt},
	}

	response, tokens, err := p.ai.Chat("gpt-4o-mini", messages)
	if err != nil {
		return nil, fmt.Errorf("LLM summarization failed: %w", err)
	}

	jsonStr := cleanLLMJSON(response)

	var result ProcessedObservation
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, fmt.Errorf("failed to parse LLM response: %w (%s)", err, jsonStr)
	}

	// 2. Generate Embedding for narrative
	embedding, err := p.ai.Embed(result.Narrative)
	if err != nil {
		return nil, fmt.Errorf("failed to generate embedding: %w", err)
	}

	// 3. Create Observation record
	obs := &store.Observation{
		ID:         commit.Hash,
		SessionID:  sessionID,
		Type:       result.Type,
		Tags:       strings.Join(result.Tags, ","),
		Title:      result.Title,
		Narrative:  result.Narrative,
		RawData:    diff,
		Embedding:  embedding,
		TokenCount: tokens,
	}

	// 4. Save to store
	if err := p.store.StoreObservation(ctx, *obs); err != nil {
		return nil, err
	}

	return obs, nil
}

func (p *Processor) ProcessArtifact(ctx context.Context, sessionID string, art ArtifactInfo) (*store.Observation, error) {
	// 1. Summarize artifact using LLM
	prompt := fmt.Sprintf(`Analyze the following markdown document (artifact) from the project.
Provide a concise title, a 2-3 sentence summary (narrative), and a few concept tags.
If it's an implementation plan, summarize the main goals. If it's documentation, summarize the component/feature it describes.

Path: %s
Content:
%s

Return ONLY a JSON object with keys: type (set as 'artifact'), title, narrative, tags (array of strings).`, art.Path, art.Content)

	messages := []embeddings.ChatMessage{
		{Role: "system", Content: "You are an expert technical writer and architect."},
		{Role: "user", Content: prompt},
	}

	response, tokens, err := p.ai.Chat("gpt-4o-mini", messages)
	if err != nil {
		return nil, fmt.Errorf("artifact summarization failed: %w", err)
	}

	jsonStr := cleanLLMJSON(response)

	var result ProcessedObservation
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, fmt.Errorf("failed to parse artifact response: %w (%s)", err, jsonStr)
	}

	// 2. Embedding
	embedding, err := p.ai.Embed(result.Narrative)
	if err != nil {
		return nil, err
	}

	// 3. Record
	obs := &store.Observation{
		ID:         "art_" + art.Hash[:12],
		SessionID:  sessionID,
		Type:       "artifact",
		Tags:       strings.Join(result.Tags, ","),
		Title:      result.Title,
		Narrative:  result.Narrative,
		RawData:    art.Path,
		Embedding:  embedding,
		TokenCount: tokens,
	}

	if err := p.store.StoreObservation(ctx, *obs); err != nil {
		return nil, err
	}

	return obs, nil
}

func (p *Processor) SyncProjectHistory(projectPath string, observations []store.Observation) error {
	if len(observations) == 0 {
		return nil
	}

	historyPath := filepath.Join(projectPath, ProjectHistoryFile)

	f, err := os.OpenFile(historyPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open history file %s: %w", historyPath, err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err == nil && info.Size() == 0 {
		f.WriteString("# 📜 Project History (Shadow Memory)\n\nThis file is automatically maintained by Antigravity-Mem.\n\n")
	}

	for _, obs := range observations {
		dateStr := time.Unix(obs.CreatedAt, 0).Format("2006-01-02 15:04:05")
		entry := fmt.Sprintf("## [%s] %s\n\n**Type**: %s\n**Tags**: %s\n\n%s\n\n---\n\n",
			dateStr, obs.Title, obs.Type, obs.Tags, obs.Narrative)
		if _, err := f.WriteString(entry); err != nil {
			return err
		}
	}

	return nil
}

func cleanLLMJSON(response string) string {
	res := strings.TrimSpace(response)
	res = strings.TrimPrefix(res, "```json")
	res = strings.TrimSuffix(res, "```")
	return strings.TrimSpace(res)
}
