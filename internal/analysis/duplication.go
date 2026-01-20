package analysis

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	"github.com/context-plus/server/internal/store"
)

type CodeClone struct {
	FilePath  string   `json:"file_path"`
	StartLine int      `json:"start_line"`
	EndLine   int      `json:"end_line"`
	Code      string   `json:"code"`
	Hash      string   `json:"hash"`
	Tokens    []string `json:"tokens,omitempty"`
}

type CloneGroup struct {
	ID         string      `json:"id"`
	Clones     []CodeClone `json:"clones"`
	CloneCount int         `json:"clone_count"`
	Similarity float64     `json:"similarity"`
	LineCount  int         `json:"line_count"`
	CloneType  string      `json:"clone_type"`
}

type SimilarCode struct {
	Source     CodeClone `json:"source"`
	Similar    CodeClone `json:"similar"`
	Similarity float64   `json:"similarity"`
	MatchType  string    `json:"match_type"`
}

type RefactoringOpportunity struct {
	CloneGroup      CloneGroup `json:"clone_group"`
	Recommendation  string     `json:"recommendation"`
	EstimatedSaving int        `json:"estimated_saving"`
	Priority        string     `json:"priority"`
	Reason          string     `json:"reason"`
}

func (gb *GraphBuilder) FindSimilarCode(ctx context.Context, filePath string, minSimilarity float64) ([]SimilarCode, error) {
	if minSimilarity == 0 {
		minSimilarity = 0.8
	}

	sourceChunks, err := gb.getCodeChunks(ctx, filePath)
	if err != nil {
		return nil, err
	}

	allFiles, err := gb.store.ListFiles(ctx)
	if err != nil {
		return nil, err
	}

	var results []SimilarCode

	for _, sourceChunk := range sourceChunks {
		sourceTokens := tokenizeCode(sourceChunk.Text)
		sourceHash := hashTokens(sourceTokens)

		for _, file := range allFiles {
			if file.Path == filePath {
				continue
			}

			targetChunks, err := gb.getCodeChunks(ctx, file.Path)
			if err != nil {
				continue
			}

			for _, targetChunk := range targetChunks {
				targetTokens := tokenizeCode(targetChunk.Text)
				targetHash := hashTokens(targetTokens)

				similarity := calculateSimilarity(sourceTokens, targetTokens)

				if similarity >= minSimilarity {
					matchType := "token-based"
					if sourceHash == targetHash {
						matchType = "exact"
						similarity = 1.0
					}

					results = append(results, SimilarCode{
						Source: CodeClone{
							FilePath:  filePath,
							StartLine: sourceChunk.StartLine,
							EndLine:   sourceChunk.EndLine,
							Code:      sourceChunk.Text,
							Hash:      sourceHash,
							Tokens:    sourceTokens,
						},
						Similar: CodeClone{
							FilePath:  file.Path,
							StartLine: targetChunk.StartLine,
							EndLine:   targetChunk.EndLine,
							Code:      targetChunk.Text,
							Hash:      targetHash,
							Tokens:    targetTokens,
						},
						Similarity: similarity,
						MatchType:  matchType,
					})
				}
			}
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Similarity > results[j].Similarity
	})

	return results, nil
}

func (gb *GraphBuilder) GetCloneGroups(ctx context.Context, minCloneSize int, minSimilarity float64) ([]CloneGroup, error) {
	if minCloneSize == 0 {
		minCloneSize = 5
	}
	if minSimilarity == 0 {
		minSimilarity = 0.9
	}

	files, err := gb.store.ListFiles(ctx)
	if err != nil {
		return nil, err
	}

	cloneMap := make(map[string][]CodeClone)

	for _, file := range files {
		chunks, err := gb.getCodeChunks(ctx, file.Path)
		if err != nil {
			continue
		}

		for _, chunk := range chunks {
			lineCount := chunk.EndLine - chunk.StartLine + 1
			if lineCount < minCloneSize {
				continue
			}

			tokens := tokenizeCode(chunk.Text)
			chunkHash := hashTokens(tokens)

			clone := CodeClone{
				FilePath:  file.Path,
				StartLine: chunk.StartLine,
				EndLine:   chunk.EndLine,
				Code:      chunk.Text,
				Hash:      chunkHash,
				Tokens:    tokens,
			}

			cloneMap[chunkHash] = append(cloneMap[chunkHash], clone)
		}
	}

	var groups []CloneGroup
	groupID := 1

	for _, clones := range cloneMap {
		if len(clones) < 2 {
			continue
		}

		lineCount := 0
		if len(clones) > 0 {
			lineCount = clones[0].EndLine - clones[0].StartLine + 1
		}

		cloneType := "exact"
		similarity := 1.0

		group := CloneGroup{
			ID:         fmt.Sprintf("clone-group-%d", groupID),
			Clones:     clones,
			CloneCount: len(clones),
			Similarity: similarity,
			LineCount:  lineCount,
			CloneType:  cloneType,
		}

		groups = append(groups, group)
		groupID++
	}

	similarGroups := gb.findSimilarCloneGroups(ctx, files, minCloneSize, minSimilarity)
	groups = append(groups, similarGroups...)

	sort.Slice(groups, func(i, j int) bool {
		savingI := groups[i].CloneCount * groups[i].LineCount
		savingJ := groups[j].CloneCount * groups[j].LineCount
		return savingI > savingJ
	})

	return groups, nil
}

func (gb *GraphBuilder) findSimilarCloneGroups(ctx context.Context, files []store.FileMeta, minCloneSize int, minSimilarity float64) []CloneGroup {
	type tokenGroup struct {
		tokens []string
		clones []CodeClone
	}

	var tokenGroups []tokenGroup

	for _, file := range files {
		chunks, err := gb.getCodeChunks(ctx, file.Path)
		if err != nil {
			continue
		}

		for _, chunk := range chunks {
			lineCount := chunk.EndLine - chunk.StartLine + 1
			if lineCount < minCloneSize {
				continue
			}

			tokens := tokenizeCode(chunk.Text)
			clone := CodeClone{
				FilePath:  file.Path,
				StartLine: chunk.StartLine,
				EndLine:   chunk.EndLine,
				Code:      chunk.Text,
				Hash:      hashTokens(tokens),
				Tokens:    tokens,
			}

			matched := false
			for i := range tokenGroups {
				similarity := calculateSimilarity(tokenGroups[i].tokens, tokens)
				if similarity >= minSimilarity {
					tokenGroups[i].clones = append(tokenGroups[i].clones, clone)
					matched = true
					break
				}
			}

			if !matched {
				tokenGroups = append(tokenGroups, tokenGroup{
					tokens: tokens,
					clones: []CodeClone{clone},
				})
			}
		}
	}

	var groups []CloneGroup
	groupID := 1000

	for _, tg := range tokenGroups {
		if len(tg.clones) < 2 {
			continue
		}

		lineCount := 0
		if len(tg.clones) > 0 {
			lineCount = tg.clones[0].EndLine - tg.clones[0].StartLine + 1
		}

		avgSimilarity := 0.0
		count := 0
		for i := 0; i < len(tg.clones); i++ {
			for j := i + 1; j < len(tg.clones); j++ {
				avgSimilarity += calculateSimilarity(tg.clones[i].Tokens, tg.clones[j].Tokens)
				count++
			}
		}
		if count > 0 {
			avgSimilarity /= float64(count)
		}

		group := CloneGroup{
			ID:         fmt.Sprintf("clone-group-%d", groupID),
			Clones:     tg.clones,
			CloneCount: len(tg.clones),
			Similarity: avgSimilarity,
			LineCount:  lineCount,
			CloneType:  "similar",
		}

		groups = append(groups, group)
		groupID++
	}

	return groups
}

func (gb *GraphBuilder) SuggestRefactoring(ctx context.Context, minCloneSize int, minSimilarity float64) ([]RefactoringOpportunity, error) {
	groups, err := gb.GetCloneGroups(ctx, minCloneSize, minSimilarity)
	if err != nil {
		return nil, err
	}

	var opportunities []RefactoringOpportunity

	for _, group := range groups {
		if group.CloneCount < 2 {
			continue
		}

		estimatedSaving := (group.CloneCount - 1) * group.LineCount

		priority := "low"
		if estimatedSaving > 100 {
			priority = "high"
		} else if estimatedSaving > 50 {
			priority = "medium"
		}

		recommendation := ""
		reason := ""

		if group.CloneType == "exact" {
			recommendation = fmt.Sprintf("Extract %d lines into a shared function or module", group.LineCount)
			reason = fmt.Sprintf("Found %d exact duplicates. Extracting would save %d lines of code",
				group.CloneCount, estimatedSaving)
		} else {
			recommendation = fmt.Sprintf("Consider extracting common logic from %d similar code blocks", group.CloneCount)
			reason = fmt.Sprintf("Found %d similar code blocks (%.0f%% similar). Refactoring could save ~%d lines",
				group.CloneCount, group.Similarity*100, estimatedSaving)
		}

		opportunities = append(opportunities, RefactoringOpportunity{
			CloneGroup:      group,
			Recommendation:  recommendation,
			EstimatedSaving: estimatedSaving,
			Priority:        priority,
			Reason:          reason,
		})
	}

	sort.Slice(opportunities, func(i, j int) bool {
		return opportunities[i].EstimatedSaving > opportunities[j].EstimatedSaving
	})

	return opportunities, nil
}

func (gb *GraphBuilder) getCodeChunks(ctx context.Context, filePath string) ([]store.CodeChunk, error) {
	return gb.store.SearchChunks(ctx, filePath, 1000)
}

func tokenizeCode(code string) []string {
	code = strings.ToLower(code)

	code = strings.ReplaceAll(code, "\t", " ")
	code = strings.ReplaceAll(code, "\n", " ")
	code = strings.ReplaceAll(code, "\r", " ")

	for strings.Contains(code, "  ") {
		code = strings.ReplaceAll(code, "  ", " ")
	}

	delimiters := []string{
		" ", "(", ")", "{", "}", "[", "]", ";", ",", ".", ":",
		"=", "+", "-", "*", "/", "<", ">", "!", "&", "|", "^",
	}

	tokens := []string{code}
	for _, delim := range delimiters {
		var newTokens []string
		for _, token := range tokens {
			parts := strings.Split(token, delim)
			for _, part := range parts {
				if part != "" && part != " " {
					newTokens = append(newTokens, part)
				}
			}
		}
		tokens = newTokens
	}

	var filtered []string
	stopWords := map[string]bool{
		"the": true, "a": true, "an": true, "and": true, "or": true,
		"but": true, "in": true, "on": true, "at": true, "to": true,
		"for": true, "of": true, "with": true, "by": true,
	}

	for _, token := range tokens {
		if len(token) > 1 && !stopWords[token] {
			filtered = append(filtered, token)
		}
	}

	return filtered
}

func hashTokens(tokens []string) string {
	joined := strings.Join(tokens, "|")
	hash := sha256.Sum256([]byte(joined))
	return hex.EncodeToString(hash[:])
}

func calculateSimilarity(tokens1, tokens2 []string) float64 {
	if len(tokens1) == 0 || len(tokens2) == 0 {
		return 0.0
	}

	set1 := make(map[string]int)
	set2 := make(map[string]int)

	for _, token := range tokens1 {
		set1[token]++
	}
	for _, token := range tokens2 {
		set2[token]++
	}

	intersection := 0
	for token, count1 := range set1 {
		if count2, exists := set2[token]; exists {
			if count1 < count2 {
				intersection += count1
			} else {
				intersection += count2
			}
		}
	}

	union := len(tokens1) + len(tokens2) - intersection

	if union == 0 {
		return 0.0
	}

	return float64(intersection) / float64(union)
}
