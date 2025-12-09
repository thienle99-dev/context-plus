package optimization

import (
	"bufio"
	"regexp"
	"strings"
)

type Compressor struct {
	level string
}

func NewCompressor(level string) *Compressor {
	if level == "" {
		level = "moderate"
	}
	return &Compressor{level: level}
}

type CompressionResult struct {
	OriginalCode     string  `json:"original_code"`
	CompressedCode   string  `json:"compressed_code"`
	OriginalSize     int     `json:"original_size"`
	CompressedSize   int     `json:"compressed_size"`
	CompressionRatio float64 `json:"compression_ratio"`
	Level            string  `json:"level"`
}

func (c *Compressor) Compress(code string) CompressionResult {
	originalSize := len(code)
	compressed := code

	switch c.level {
	case "minimal":
		compressed = c.compressMinimal(code)
	case "moderate":
		compressed = c.compressModerate(code)
	case "aggressive":
		compressed = c.compressAggressive(code)
	default:
		compressed = c.compressModerate(code)
	}

	compressedSize := len(compressed)
	ratio := 0.0
	if originalSize > 0 {
		ratio = float64(compressedSize) / float64(originalSize)
	}

	return CompressionResult{
		OriginalCode:     code,
		CompressedCode:   compressed,
		OriginalSize:     originalSize,
		CompressedSize:   compressedSize,
		CompressionRatio: ratio,
		Level:            c.level,
	}
}

func (c *Compressor) compressMinimal(code string) string {
	code = removeComments(code)
	code = normalizeWhitespace(code)
	return code
}

func (c *Compressor) compressModerate(code string) string {
	code = c.compressMinimal(code)
	code = removeEmptyLines(code)
	code = trimLines(code)
	return code
}

func (c *Compressor) compressAggressive(code string) string {
	code = c.compressModerate(code)
	code = removeDebugStatements(code)
	code = compactSpacing(code)
	return code
}

func removeComments(code string) string {
	singleLineComment := regexp.MustCompile(`//.*$`)
	multiLineComment := regexp.MustCompile(`/\*[\s\S]*?\*/`)

	lines := strings.Split(code, "\n")
	var result []string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "///") ||
			strings.HasPrefix(trimmed, "/**") ||
			strings.Contains(trimmed, "@param") ||
			strings.Contains(trimmed, "@return") {
			result = append(result, line)
			continue
		}

		cleaned := singleLineComment.ReplaceAllString(line, "")
		if strings.TrimSpace(cleaned) != "" {
			result = append(result, cleaned)
		}
	}

	joined := strings.Join(result, "\n")
	joined = multiLineComment.ReplaceAllString(joined, "")

	return joined
}

func normalizeWhitespace(code string) string {
	multiSpace := regexp.MustCompile(`[ \t]+`)
	code = multiSpace.ReplaceAllString(code, " ")

	multiNewline := regexp.MustCompile(`\n{3,}`)
	code = multiNewline.ReplaceAllString(code, "\n\n")

	return code
}

func removeEmptyLines(code string) string {
	lines := strings.Split(code, "\n")
	var result []string

	for _, line := range lines {
		if strings.TrimSpace(line) != "" {
			result = append(result, line)
		}
	}

	return strings.Join(result, "\n")
}

func trimLines(code string) string {
	scanner := bufio.NewScanner(strings.NewReader(code))
	var result []string

	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimRight(line, " \t")
		result = append(result, trimmed)
	}

	return strings.Join(result, "\n")
}

func removeDebugStatements(code string) string {
	debugPatterns := []*regexp.Regexp{
		regexp.MustCompile(`(?m)^\s*console\.log\(.*\);?\s*$`),
		regexp.MustCompile(`(?m)^\s*fmt\.Println\(.*\)\s*$`),
		regexp.MustCompile(`(?m)^\s*print\(.*\)\s*$`),
		regexp.MustCompile(`(?m)^\s*println\(.*\)\s*$`),
		regexp.MustCompile(`(?m)^\s*log\.Debug\(.*\)\s*$`),
	}

	for _, pattern := range debugPatterns {
		code = pattern.ReplaceAllString(code, "")
	}

	return code
}

func compactSpacing(code string) string {
	code = strings.ReplaceAll(code, " {", "{")
	code = strings.ReplaceAll(code, "{ ", "{")
	code = strings.ReplaceAll(code, " }", "}")
	code = strings.ReplaceAll(code, "} ", "}")
	code = strings.ReplaceAll(code, " (", "(")
	code = strings.ReplaceAll(code, "( ", "(")
	code = strings.ReplaceAll(code, " )", ")")
	code = strings.ReplaceAll(code, ") ", ")")
	code = strings.ReplaceAll(code, " ,", ",")
	code = strings.ReplaceAll(code, " ;", ";")

	return code
}
