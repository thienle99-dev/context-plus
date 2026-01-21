package api

import (
	"net/http"
	"strconv"

	"github.com/context-plus/server/internal/analysis"
	"github.com/context-plus/server/internal/security"
)

// InsightsSummary provides an overview of all insights
type InsightsSummary struct {
	SecurityIssues   int `json:"security_issues"`
	HighSeverity     int `json:"high_severity"`
	MediumSeverity   int `json:"medium_severity"`
	LowSeverity      int `json:"low_severity"`
	SecretsDetected  int `json:"secrets_detected"`
	SQLInjectionRisk int `json:"sql_injection_risk"`
	CloneGroups      int `json:"clone_groups"`
	DuplicateLines   int `json:"duplicate_lines"`
	RefactorOpps     int `json:"refactor_opportunities"`
	HighComplexity   int `json:"high_complexity_files"`
	TotalFiles       int `json:"total_files"`
}

func (s *Server) handleInsightsSummary(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		writeError(w, http.StatusBadRequest, "project_id required", getReqID(r))
		return
	}

	project, err := s.manager.GetProject(projectID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error(), getReqID(r))
		return
	}

	ctx := r.Context()
	summary := InsightsSummary{}

	// Get files for complexity analysis
	files, err := project.Store.ListFiles(ctx)
	if err == nil {
		summary.TotalFiles = len(files)
		for _, file := range files {
			if file.Complexity > 15 {
				summary.HighComplexity++
			}
		}
	}

	// Security scan
	scanner := security.NewScanner(project.Store)
	issues, err := scanner.ScanSecurityIssues(ctx, "")
	if err == nil {
		summary.SecurityIssues = len(issues)
		for _, issue := range issues {
			switch issue.Severity {
			case "high":
				summary.HighSeverity++
			case "medium":
				summary.MediumSeverity++
			case "low":
				summary.LowSeverity++
			}
		}
	}

	// Secrets detection
	secrets, err := scanner.DetectHardcodedSecrets(ctx, "")
	if err == nil {
		summary.SecretsDetected = len(secrets)
	}

	// SQL Injection
	sqlRisks, err := scanner.CheckSQLInjection(ctx, "")
	if err == nil {
		summary.SQLInjectionRisk = len(sqlRisks)
	}

	// Clone/duplication analysis
	builder := analysis.NewGraphBuilder(project.Store)
	cloneGroups, err := builder.GetCloneGroups(ctx, 5, 0.8)
	if err == nil {
		summary.CloneGroups = len(cloneGroups)
		for _, group := range cloneGroups {
			summary.DuplicateLines += group.LineCount * group.CloneCount
		}
	}

	// Refactoring opportunities
	refactorOpps, err := builder.SuggestRefactoring(ctx, 5, 0.8)
	if err == nil {
		summary.RefactorOpps = len(refactorOpps)
	}

	writeJSON(w, http.StatusOK, summary, getReqID(r))
}

func (s *Server) handleSecurityInsights(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		writeError(w, http.StatusBadRequest, "project_id required", getReqID(r))
		return
	}

	project, err := s.manager.GetProject(projectID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error(), getReqID(r))
		return
	}

	ctx := r.Context()
	scanner := security.NewScanner(project.Store)

	// Get all security data
	issues, _ := scanner.ScanSecurityIssues(ctx, "")
	secrets, _ := scanner.DetectHardcodedSecrets(ctx, "")
	sqlRisks, _ := scanner.CheckSQLInjection(ctx, "")

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"project_id":     projectID,
		"issues":         issues,
		"issues_count":   len(issues),
		"secrets":        secrets,
		"secrets_count":  len(secrets),
		"sql_risks":      sqlRisks,
		"sql_risk_count": len(sqlRisks),
	}, getReqID(r))
}

func (s *Server) handleDuplicationInsights(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		writeError(w, http.StatusBadRequest, "project_id required", getReqID(r))
		return
	}

	minSizeStr := r.URL.Query().Get("min_size")
	minSize := 5
	if minSizeStr != "" {
		if v, err := strconv.Atoi(minSizeStr); err == nil && v > 0 {
			minSize = v
		}
	}

	minSimStr := r.URL.Query().Get("min_similarity")
	minSimilarity := 0.8
	if minSimStr != "" {
		if v, err := strconv.ParseFloat(minSimStr, 64); err == nil && v > 0 {
			minSimilarity = v
		}
	}

	project, err := s.manager.GetProject(projectID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error(), getReqID(r))
		return
	}

	ctx := r.Context()
	builder := analysis.NewGraphBuilder(project.Store)

	cloneGroups, err := builder.GetCloneGroups(ctx, minSize, minSimilarity)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), getReqID(r))
		return
	}

	refactorOpps, err := builder.SuggestRefactoring(ctx, minSize, minSimilarity)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), getReqID(r))
		return
	}

	// Calculate stats
	totalDuplicateLines := 0
	for _, group := range cloneGroups {
		totalDuplicateLines += group.LineCount * (group.CloneCount - 1) // -1 because one is original
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"project_id":            projectID,
		"clone_groups":          cloneGroups,
		"clone_groups_count":    len(cloneGroups),
		"refactor_opportunities": refactorOpps,
		"refactor_count":        len(refactorOpps),
		"total_duplicate_lines": totalDuplicateLines,
	}, getReqID(r))
}

func (s *Server) handleComplexityInsights(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		writeError(w, http.StatusBadRequest, "project_id required", getReqID(r))
		return
	}

	project, err := s.manager.GetProject(projectID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error(), getReqID(r))
		return
	}

	ctx := r.Context()
	files, err := project.Store.ListFiles(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), getReqID(r))
		return
	}

	// Categorize by complexity
	type FileComplexity struct {
		Path       string `json:"path"`
		Complexity int    `json:"complexity"`
		LOC        int    `json:"loc"`
		Language   string `json:"language"`
		Risk       string `json:"risk"`
	}

	var complexityData []FileComplexity
	var highComplexity, mediumComplexity, lowComplexity int
	totalComplexity := 0

	for _, file := range files {
		risk := "low"
		if file.Complexity > 20 {
			risk = "high"
			highComplexity++
		} else if file.Complexity > 10 {
			risk = "medium"
			mediumComplexity++
		} else {
			lowComplexity++
		}

		totalComplexity += file.Complexity

		complexityData = append(complexityData, FileComplexity{
			Path:       file.Path,
			Complexity: file.Complexity,
			LOC:        file.LOC,
			Language:   file.Language,
			Risk:       risk,
		})
	}

	avgComplexity := 0.0
	if len(files) > 0 {
		avgComplexity = float64(totalComplexity) / float64(len(files))
	}

	// Sort by complexity (highest first) - already structured data
	// Note: For simplicity, we'll let the frontend sort

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"project_id":        projectID,
		"files":             complexityData,
		"total_files":       len(files),
		"high_complexity":   highComplexity,
		"medium_complexity": mediumComplexity,
		"low_complexity":    lowComplexity,
		"average":           avgComplexity,
		"total":             totalComplexity,
	}, getReqID(r))
}
