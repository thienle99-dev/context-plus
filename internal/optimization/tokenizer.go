package optimization

import (
	"regexp"
	"strings"
	"unicode"
)

type Tokenizer struct {
	language string
}

func NewTokenizer(language string) *Tokenizer {
	return &Tokenizer{language: language}
}

type TokenEstimate struct {
	CharCount        int     `json:"char_count"`
	TokenCount       int     `json:"token_count"`
	EstimatedCost    float64 `json:"estimated_cost"`
	CharToTokenRatio float64 `json:"char_to_token_ratio"`
}

var keywordPatterns = map[string]*regexp.Regexp{
	"go":         regexp.MustCompile(`\b(func|type|struct|interface|package|import|var|const|if|for|range|return|defer|go|chan|select|case|default)\b`),
	"typescript": regexp.MustCompile(`\b(function|class|interface|type|const|let|var|import|export|async|await|return|if|for|while|switch|case|default)\b`),
	"javascript": regexp.MustCompile(`\b(function|class|const|let|var|import|export|async|await|return|if|for|while|switch|case|default)\b`),
	"python":     regexp.MustCompile(`\b(def|class|import|from|return|if|elif|else|for|while|try|except|finally|with|async|await)\b`),
	"java":       regexp.MustCompile(`\b(public|private|protected|class|interface|enum|extends|implements|new|this|super|return|if|else|switch|case|default|while|do|for|break|continue|try|catch|finally|throw|throws|import|package|final|static|void|int|boolean|true|false|null)\b`),
	"c":          regexp.MustCompile(`\b(auto|break|case|char|const|continue|default|do|double|else|enum|extern|float|for|goto|if|int|long|register|return|short|signed|sizeof|static|struct|switch|typedef|union|unsigned|void|volatile|while)\b`),
	"cpp":        regexp.MustCompile(`\b(class|public|private|protected|virtual|friend|new|delete|this|operator|template|typename|namespace|using|try|catch|throw|const_cast|static_cast|dynamic_cast|reinterpret_cast|bool|true|false)\b`),
	"rust":       regexp.MustCompile(`\b(fn|let|mut|if|else|match|loop|while|for|return|break|continue|struct|enum|trait|impl|pub|use|mod|crate|super|self|Self|type|const|static|move|async|await|unsafe|where|dyn)\b`),
	"php":        regexp.MustCompile(`\b(function|class|interface|trait|extends|implements|public|private|protected|static|final|abstract|const|var|echo|print|return|if|else|elseif|switch|case|default|while|do|for|foreach|break|continue|try|catch|finally|throw|new|clone|instanceof|namespace|use|include|require)\b`),
}

func (t *Tokenizer) EstimateTokens(content string) TokenEstimate {
	charCount := len(content)

	baseTokens := float64(charCount) / 4.0

	keywordBonus := 0.0
	if pattern, exists := keywordPatterns[t.language]; exists {
		keywords := pattern.FindAllString(content, -1)
		keywordBonus = float64(len(keywords)) * 0.2
	}

	operatorCount := countOperators(content)
	operatorBonus := float64(operatorCount) * 0.1

	symbolCount := countSymbols(content)
	symbolBonus := float64(symbolCount) * 0.15

	totalTokens := int(baseTokens + keywordBonus + operatorBonus + symbolBonus)

	costPer1kTokens := 0.01
	estimatedCost := (float64(totalTokens) / 1000.0) * costPer1kTokens

	ratio := 0.0
	if charCount > 0 {
		ratio = float64(totalTokens) / float64(charCount)
	}

	return TokenEstimate{
		CharCount:        charCount,
		TokenCount:       totalTokens,
		EstimatedCost:    estimatedCost,
		CharToTokenRatio: ratio,
	}
}

func (t *Tokenizer) EstimateBatch(contents []string) []TokenEstimate {
	estimates := make([]TokenEstimate, len(contents))
	for i, content := range contents {
		estimates[i] = t.EstimateTokens(content)
	}
	return estimates
}

func countOperators(content string) int {
	operators := []string{
		"==", "!=", "<=", ">=", "&&", "||", "++", "--",
		"+", "-", "*", "/", "%", "=", "<", ">", "!", "&", "|",
	}

	count := 0
	for _, op := range operators {
		count += strings.Count(content, op)
	}
	return count
}

func countSymbols(content string) int {
	count := 0
	for _, r := range content {
		if unicode.IsUpper(r) || r == '_' {
			count++
		}
	}
	return count
}

func CalculateSavings(original, optimized TokenEstimate) map[string]interface{} {
	tokenSavings := original.TokenCount - optimized.TokenCount
	percentSavings := 0.0
	if original.TokenCount > 0 {
		percentSavings = (float64(tokenSavings) / float64(original.TokenCount)) * 100.0
	}

	costSavings := original.EstimatedCost - optimized.EstimatedCost

	return map[string]interface{}{
		"token_savings":    tokenSavings,
		"percent_savings":  percentSavings,
		"cost_savings":     costSavings,
		"original_tokens":  original.TokenCount,
		"optimized_tokens": optimized.TokenCount,
	}
}
