package security

import (
	"bufio"
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/context-plus/server/internal/store"
)

type Scanner struct {
	store *store.Store
}

func NewScanner(s *store.Store) *Scanner {
	return &Scanner{store: s}
}

type SecurityIssue struct {
	FilePath       string `json:"file_path"`
	Line           int    `json:"line"`
	Column         int    `json:"column"`
	Severity       string `json:"severity"`
	Type           string `json:"type"`
	Description    string `json:"description"`
	Code           string `json:"code"`
	Recommendation string `json:"recommendation"`
}

type SecretMatch struct {
	FilePath   string `json:"file_path"`
	Line       int    `json:"line"`
	SecretType string `json:"secret_type"`
	Match      string `json:"match"`
	Confidence string `json:"confidence"`
}

type SQLInjectionRisk struct {
	FilePath    string `json:"file_path"`
	Line        int    `json:"line"`
	Function    string `json:"function"`
	RiskLevel   string `json:"risk_level"`
	Description string `json:"description"`
	Code        string `json:"code"`
}

var secretPatterns = map[string]*regexp.Regexp{
	"AWS Access Key":      regexp.MustCompile(`(?i)AKIA[0-9A-Z]{16}`),
	"AWS Secret Key":      regexp.MustCompile(`(?i)aws.{0,20}?['\"][0-9a-zA-Z/+]{40}['\"]`),
	"GitHub Token":        regexp.MustCompile(`(?i)gh[pousr]_[0-9a-zA-Z]{36}`),
	"Generic API Key":     regexp.MustCompile(`(?i)api[_-]?key['\"]?\s*[:=]\s*['\"]([0-9a-zA-Z\-_]{20,})['\"]`),
	"Generic Secret":      regexp.MustCompile(`(?i)secret['\"]?\s*[:=]\s*['\"]([0-9a-zA-Z\-_]{20,})['\"]`),
	"Password":            regexp.MustCompile(`(?i)password['\"]?\s*[:=]\s*['\"]([^'\"]{8,})['\"]`),
	"Private Key":         regexp.MustCompile(`-----BEGIN (RSA|DSA|EC|OPENSSH) PRIVATE KEY-----`),
	"JWT Token":           regexp.MustCompile(`eyJ[A-Za-z0-9-_=]+\.eyJ[A-Za-z0-9-_=]+\.?[A-Za-z0-9-_.+/=]*`),
	"Google API Key":      regexp.MustCompile(`AIza[0-9A-Za-z\-_]{35}`),
	"Slack Token":         regexp.MustCompile(`xox[baprs]-[0-9]{12}-[0-9]{12}-[0-9a-zA-Z]{24}`),
	"Stripe API Key":      regexp.MustCompile(`(?i)sk_live_[0-9a-zA-Z]{24}`),
	"Database Connection": regexp.MustCompile(`(?i)(mongodb|mysql|postgres|redis)://[^\s'"]+`),
}

var sqlInjectionPatterns = []struct {
	pattern     *regexp.Regexp
	description string
	riskLevel   string
}{
	{
		pattern:     regexp.MustCompile(`(?i)db\.Query\([^)]*\+[^)]*\)`),
		description: "String concatenation in SQL query (Go)",
		riskLevel:   "high",
	},
	{
		pattern:     regexp.MustCompile(`(?i)db\.Exec\([^)]*\+[^)]*\)`),
		description: "String concatenation in SQL execution (Go)",
		riskLevel:   "high",
	},
	{
		pattern:     regexp.MustCompile(`(?i)fmt\.Sprintf\([^)]*SELECT[^)]*\)`),
		description: "Dynamic SQL query construction with Sprintf",
		riskLevel:   "high",
	},
	{
		pattern:     regexp.MustCompile(`(?i)execute\([^)]*%s[^)]*\)`),
		description: "String formatting in SQL execute (Python)",
		riskLevel:   "high",
	},
	{
		pattern:     regexp.MustCompile(`(?i)query\([^)]*\$\{[^}]+\}[^)]*\)`),
		description: "Template literals in SQL query (JavaScript)",
		riskLevel:   "high",
	},
}

var commonVulnerabilities = []struct {
	pattern     *regexp.Regexp
	vulnType    string
	description string
	severity    string
}{
	{
		pattern:     regexp.MustCompile(`(?i)eval\s*\(`),
		vulnType:    "code_injection",
		description: "Use of eval() can lead to code injection",
		severity:    "high",
	},
	{
		pattern:     regexp.MustCompile(`(?i)exec\s*\(`),
		vulnType:    "command_injection",
		description: "Use of exec() may allow command injection",
		severity:    "high",
	},
	{
		pattern:     regexp.MustCompile(`(?i)innerHTML\s*=`),
		vulnType:    "xss",
		description: "Direct innerHTML assignment can lead to XSS",
		severity:    "medium",
	},
	{
		pattern:     regexp.MustCompile(`(?i)dangerouslySetInnerHTML`),
		vulnType:    "xss",
		description: "dangerouslySetInnerHTML can lead to XSS if not sanitized",
		severity:    "medium",
	},
	{
		pattern:     regexp.MustCompile(`(?i)crypto\.md5|hashlib\.md5`),
		vulnType:    "weak_crypto",
		description: "MD5 is cryptographically broken and should not be used",
		severity:    "medium",
	},
	{
		pattern:     regexp.MustCompile(`(?i)crypto\.sha1|hashlib\.sha1`),
		vulnType:    "weak_crypto",
		description: "SHA1 is deprecated and should not be used for security",
		severity:    "low",
	},
	{
		pattern:     regexp.MustCompile(`(?i)http://`),
		vulnType:    "insecure_protocol",
		description: "Use of HTTP instead of HTTPS",
		severity:    "low",
	},
}

func (s *Scanner) ScanSecurityIssues(ctx context.Context, filePath string) ([]SecurityIssue, error) {
	files, err := s.getFilesToScan(ctx, filePath)
	if err != nil {
		return nil, err
	}

	var issues []SecurityIssue

	for _, file := range files {
		content, err := s.getFileContent(ctx, file.Path)
		if err != nil {
			continue
		}

		fileIssues := s.scanFileForVulnerabilities(file.Path, content)
		issues = append(issues, fileIssues...)
	}

	return issues, nil
}

func (s *Scanner) DetectHardcodedSecrets(ctx context.Context, filePath string) ([]SecretMatch, error) {
	files, err := s.getFilesToScan(ctx, filePath)
	if err != nil {
		return nil, err
	}

	var secrets []SecretMatch

	for _, file := range files {
		content, err := s.getFileContent(ctx, file.Path)
		if err != nil {
			continue
		}

		fileSecrets := s.scanFileForSecrets(file.Path, content)
		secrets = append(secrets, fileSecrets...)
	}

	return secrets, nil
}

func (s *Scanner) CheckSQLInjection(ctx context.Context, filePath string) ([]SQLInjectionRisk, error) {
	files, err := s.getFilesToScan(ctx, filePath)
	if err != nil {
		return nil, err
	}

	var risks []SQLInjectionRisk

	for _, file := range files {
		content, err := s.getFileContent(ctx, file.Path)
		if err != nil {
			continue
		}

		fileRisks := s.scanFileForSQLInjection(file.Path, content)
		risks = append(risks, fileRisks...)
	}

	return risks, nil
}

func (s *Scanner) scanFileForVulnerabilities(filePath, content string) []SecurityIssue {
	var issues []SecurityIssue
	scanner := bufio.NewScanner(strings.NewReader(content))
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		for _, vuln := range commonVulnerabilities {
			if vuln.pattern.MatchString(line) {
				issues = append(issues, SecurityIssue{
					FilePath:       filePath,
					Line:           lineNum,
					Severity:       vuln.severity,
					Type:           vuln.vulnType,
					Description:    vuln.description,
					Code:           strings.TrimSpace(line),
					Recommendation: getRecommendation(vuln.vulnType),
				})
			}
		}
	}

	return issues
}

func (s *Scanner) scanFileForSecrets(filePath, content string) []SecretMatch {
	var secrets []SecretMatch
	scanner := bufio.NewScanner(strings.NewReader(content))
	lineNum := 0

	excludePatterns := []*regexp.Regexp{
		regexp.MustCompile(`(?i)example|sample|test|dummy|placeholder|fake`),
		regexp.MustCompile(`(?i)TODO|FIXME|XXX`),
	}

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		isExcluded := false
		for _, exclude := range excludePatterns {
			if exclude.MatchString(line) {
				isExcluded = true
				break
			}
		}

		if isExcluded {
			continue
		}

		for secretType, pattern := range secretPatterns {
			matches := pattern.FindAllString(line, -1)
			for _, match := range matches {
				confidence := "high"
				if len(match) < 30 {
					confidence = "medium"
				}

				secrets = append(secrets, SecretMatch{
					FilePath:   filePath,
					Line:       lineNum,
					SecretType: secretType,
					Match:      maskSecret(match),
					Confidence: confidence,
				})
			}
		}
	}

	return secrets
}

func (s *Scanner) scanFileForSQLInjection(filePath, content string) []SQLInjectionRisk {
	var risks []SQLInjectionRisk
	scanner := bufio.NewScanner(strings.NewReader(content))
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		for _, pattern := range sqlInjectionPatterns {
			if pattern.pattern.MatchString(line) {
				risks = append(risks, SQLInjectionRisk{
					FilePath:    filePath,
					Line:        lineNum,
					RiskLevel:   pattern.riskLevel,
					Description: pattern.description,
					Code:        strings.TrimSpace(line),
				})
			}
		}
	}

	return risks
}

func (s *Scanner) getFilesToScan(ctx context.Context, filePath string) ([]store.FileMeta, error) {
	if filePath == "" {
		return s.store.ListFiles(ctx)
	}

	file, found, err := s.store.GetFile(ctx, filePath)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("file not found: %s", filePath)
	}

	return []store.FileMeta{file}, nil
}

func (s *Scanner) getFileContent(ctx context.Context, filePath string) (string, error) {
	// Use efficient indexed query instead of LIKE search
	chunks, err := s.store.GetChunksByFile(ctx, filePath)
	if err != nil {
		return "", fmt.Errorf("failed to get chunks for %s: %w", filePath, err)
	}

	if len(chunks) == 0 {
		return "", nil
	}

	// Chunks are ordered by start_line, so we can join them efficiently
	var content strings.Builder
	content.Grow(len(chunks) * 1000) // Pre-allocate approximate size
	for i, chunk := range chunks {
		content.WriteString(chunk.Text)
		if i < len(chunks)-1 {
			content.WriteString("\n")
		}
	}

	return content.String(), nil
}

func maskSecret(secret string) string {
	if len(secret) <= 8 {
		return "***"
	}
	return secret[:4] + "***" + secret[len(secret)-4:]
}

func getRecommendation(vulnType string) string {
	recommendations := map[string]string{
		"code_injection":    "Avoid using eval(). Use safer alternatives like JSON.parse() or specific parsers.",
		"command_injection": "Use parameterized commands or validated input. Avoid shell execution with user input.",
		"xss":               "Sanitize user input and use safe DOM manipulation methods. Consider using DOMPurify.",
		"weak_crypto":       "Use SHA-256 or stronger hashing algorithms. For passwords, use bcrypt or Argon2.",
		"insecure_protocol": "Use HTTPS instead of HTTP for all network communications.",
	}

	if rec, ok := recommendations[vulnType]; ok {
		return rec
	}
	return "Review this code for potential security issues."
}
