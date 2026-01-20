package optimization

import (
	"context"
	"sort"
	"strings"

	"github.com/context-plus/server/internal/store"
)

type RelevanceScorer struct {
	store *store.Store
}

func NewRelevanceScorer(s *store.Store) *RelevanceScorer {
	return &RelevanceScorer{store: s}
}

type RelevanceScore struct {
	FilePath       string   `json:"file_path"`
	Score          float64  `json:"score"`
	MatchedTerms   []string `json:"matched_terms"`
	ReferenceCount int      `json:"reference_count"`
	Proximity      int      `json:"proximity"`
}

func (rs *RelevanceScorer) ScoreFiles(ctx context.Context, query string, filePaths []string) []RelevanceScore {
	queryTerms := extractTerms(query)

	var scores []RelevanceScore

	for _, filePath := range filePaths {
		// Check for cancellation
		select {
		case <-ctx.Done():
			return scores
		default:
		}

		score := rs.calculateRelevance(ctx, filePath, queryTerms)
		scores = append(scores, score)
	}

	sort.Slice(scores, func(i, j int) bool {
		return scores[i].Score > scores[j].Score
	})

	return scores
}

func (rs *RelevanceScorer) GetTopFiles(ctx context.Context, query string, maxFiles int) ([]string, error) {
	files, err := rs.store.ListFiles(ctx)
	if err != nil {
		return nil, err
	}

	var filePaths []string
	for _, file := range files {
		filePaths = append(filePaths, file.Path)
	}

	scores := rs.ScoreFiles(ctx, query, filePaths)

	if maxFiles > len(scores) {
		maxFiles = len(scores)
	}

	result := make([]string, maxFiles)
	for i := 0; i < maxFiles; i++ {
		result[i] = scores[i].FilePath
	}

	return result, nil
}

func (rs *RelevanceScorer) calculateRelevance(ctx context.Context, filePath string, queryTerms []string) RelevanceScore {
	score := 0.0
	var matchedTerms []string

	keywordScore := rs.calculateKeywordMatch(ctx, filePath, queryTerms, &matchedTerms)
	score += keywordScore * 0.3

	referenceScore, refCount := rs.calculateReferenceScore(ctx, filePath, queryTerms)
	score += referenceScore * 0.25

	pathScore := rs.calculatePathSimilarity(filePath, queryTerms)
	score += pathScore * 0.2

	symbolScore := rs.calculateSymbolMatch(ctx, filePath, queryTerms)
	score += symbolScore * 0.25

	return RelevanceScore{
		FilePath:       filePath,
		Score:          score,
		MatchedTerms:   matchedTerms,
		ReferenceCount: refCount,
		Proximity:      0,
	}
}

func (rs *RelevanceScorer) calculateKeywordMatch(ctx context.Context, filePath string, queryTerms []string, matchedTerms *[]string) float64 {
	symbols, err := rs.store.GetSymbolsByFile(ctx, filePath)
	if err != nil {
		return 0.0
	}

	matches := 0
	totalTerms := len(queryTerms)

	for _, term := range queryTerms {
		termLower := strings.ToLower(term)

		for _, sym := range symbols {
			nameLower := strings.ToLower(sym.Name)
			docLower := strings.ToLower(sym.Doc)
			sigLower := strings.ToLower(sym.Signature)

			if strings.Contains(nameLower, termLower) ||
				strings.Contains(docLower, termLower) ||
				strings.Contains(sigLower, termLower) {
				matches++
				*matchedTerms = append(*matchedTerms, term)
				break
			}
		}
	}

	if totalTerms == 0 {
		return 0.0
	}

	return float64(matches) / float64(totalTerms)
}

func (rs *RelevanceScorer) calculateReferenceScore(ctx context.Context, filePath string, queryTerms []string) (float64, int) {
	symbols, err := rs.store.GetSymbolsByFile(ctx, filePath)
	if err != nil {
		return 0.0, 0
	}

	totalRefs := 0
	for _, sym := range symbols {
		refs, err := rs.store.GetReferencesTo(ctx, sym.ID)
		if err == nil {
			totalRefs += len(refs)
		}
	}

	if totalRefs > 100 {
		return 1.0, totalRefs
	}

	return float64(totalRefs) / 100.0, totalRefs
}

func (rs *RelevanceScorer) calculatePathSimilarity(filePath string, queryTerms []string) float64 {
	pathLower := strings.ToLower(filePath)

	matches := 0
	for _, term := range queryTerms {
		termLower := strings.ToLower(term)
		if strings.Contains(pathLower, termLower) {
			matches++
		}
	}

	if len(queryTerms) == 0 {
		return 0.0
	}

	return float64(matches) / float64(len(queryTerms))
}

func (rs *RelevanceScorer) calculateSymbolMatch(ctx context.Context, filePath string, queryTerms []string) float64 {
	symbols, err := rs.store.GetSymbolsByFile(ctx, filePath)
	if err != nil {
		return 0.0
	}

	if len(symbols) == 0 {
		return 0.0
	}

	matches := 0
	for _, term := range queryTerms {
		termLower := strings.ToLower(term)

		for _, sym := range symbols {
			if strings.ToLower(sym.Name) == termLower {
				matches += 2
				break
			} else if strings.Contains(strings.ToLower(sym.Name), termLower) {
				matches++
				break
			}
		}
	}

	maxPossible := len(queryTerms) * 2
	if maxPossible == 0 {
		return 0.0
	}

	return float64(matches) / float64(maxPossible)
}

func extractTerms(query string) []string {
	query = strings.ToLower(query)

	stopWords := map[string]bool{
		"the": true, "a": true, "an": true, "and": true, "or": true,
		"but": true, "in": true, "on": true, "at": true, "to": true,
		"for": true, "of": true, "with": true, "by": true, "is": true,
		"are": true, "was": true, "were": true, "how": true, "what": true,
		"where": true, "when": true, "why": true, "does": true, "do": true,
	}

	words := strings.FieldsFunc(query, func(r rune) bool {
		return !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_')
	})

	var terms []string
	for _, word := range words {
		if len(word) > 2 && !stopWords[word] {
			terms = append(terms, word)
		}
	}

	return terms
}
