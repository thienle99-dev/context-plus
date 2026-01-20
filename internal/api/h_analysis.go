package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/context-plus/server/internal/analysis"
	"github.com/context-plus/server/internal/logger"
)

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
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

	files, err := project.Store.ListFiles(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), getReqID(r))
		return
	}

	totalLOC := 0
	totalComplexity := 0
	languageCount := make(map[string]int)

	for _, file := range files {
		totalLOC += file.LOC
		totalComplexity += file.Complexity
		languageCount[file.Language]++
	}

	avgComplexity := 0.0
	if len(files) > 0 {
		avgComplexity = float64(totalComplexity) / float64(len(files))
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"project_id":         projectID,
		"total_files":        len(files),
		"total_loc":          totalLOC,
		"total_complexity":   totalComplexity,
		"average_complexity": avgComplexity,
		"languages":          languageCount,
	}, getReqID(r))
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	query := r.URL.Query().Get("q")
	mode := r.URL.Query().Get("mode") // "text" or "semantic"

	if projectID == "" || query == "" {
		writeError(w, http.StatusBadRequest, "project_id and q required", getReqID(r))
		return
	}

	project, err := s.manager.GetProject(projectID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error(), getReqID(r))
		return
	}

	var results []map[string]interface{}

	if mode == "semantic" {
		qVec, err := project.Indexer.Embed(query)
		if err != nil {
			if strings.Contains(err.Error(), "no embedder") || strings.Contains(err.Error(), "not configured") {
				writeError(w, http.StatusBadRequest, "Semantic search requires OPENAI_API_KEY environment variable.", getReqID(r))
			} else {
				writeError(w, http.StatusInternalServerError, fmt.Sprintf("Embedding failed: %v", err), getReqID(r))
			}
			return
		}

		scoredChunks, err := project.Store.SearchCodeEmbeddings(r.Context(), qVec, 20)
		if err != nil {
			writeError(w, http.StatusInternalServerError, fmt.Sprintf("Search failed: %v", err), getReqID(r))
			return
		}

		for _, item := range scoredChunks {
			results = append(results, map[string]interface{}{
				"type":       "chunk",
				"file_path":  item.FilePath,
				"start_line": item.StartLine,
				"end_line":   item.EndLine,
				"score":      item.Score,
				"text":       item.Text,
			})
		}
	} else {
		// Text search
		files, err := project.Store.ListFiles(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error(), getReqID(r))
			return
		}

		// Simple text search through file paths and symbols
		for _, file := range files {
			// Search in file path
			if strings.Contains(strings.ToLower(file.Path), strings.ToLower(query)) {
				results = append(results, map[string]interface{}{
					"type": "file",
					"path": file.Path,
					"loc":  file.LOC,
				})
			}

			// Search in symbols
			symbols, _ := project.Store.GetSymbolsByFile(r.Context(), file.Path)
			for _, sym := range symbols {
				if strings.Contains(strings.ToLower(sym.Name), strings.ToLower(query)) || strings.Contains(strings.ToLower(sym.Signature), strings.ToLower(query)) {
					results = append(results, map[string]interface{}{
						"type":      "symbol",
						"name":      sym.Name,
						"kind":      sym.Kind,
						"file_path": sym.FilePath,
						"line":      sym.StartLine,
					})
				}
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"query":   query,
		"mode":    mode,
		"count":   len(results),
		"results": results,
	}, getReqID(r))
}

func (s *Server) handleGraph(w http.ResponseWriter, r *http.Request) {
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

	builder := analysis.NewGraphBuilder(project.Store)
	graph, err := builder.GetImportGraph(r.Context(), "")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), getReqID(r))
		return
	}

	// Transform for D3.js
	type Node struct {
		ID    string `json:"id"`
		Label string `json:"label"`
		Type  string `json:"type"`
		Loc   int    `json:"loc,omitempty"`
	}
	type Link struct {
		Source string `json:"source"`
		Target string `json:"target"`
		Value  int    `json:"value"`
	}

	var nodes []Node
	var links []Link
	seenNodes := make(map[string]bool)

	// Add nodes from graph
	for path := range graph.Nodes {
		label := path
		if idx := strings.LastIndex(path, "/"); idx != -1 {
			label = path[idx+1:]
		} else if idx := strings.LastIndex(path, "\\"); idx != -1 {
			label = path[idx+1:]
		}

		nodes = append(nodes, Node{
			ID:    path,
			Label: label,
			Type:  "file",
		})
		seenNodes[path] = true
	}

	// Add edges
	for _, edge := range graph.Edges {
		// Ensure target node exists (might be an external import)
		if !seenNodes[edge.To] {
			label := edge.To
			if idx := strings.LastIndex(edge.To, "/"); idx != -1 {
				label = edge.To[idx+1:]
			}
			nodes = append(nodes, Node{
				ID:    edge.To,
				Label: label,
				Type:  "external",
			})
			seenNodes[edge.To] = true
		}

		links = append(links, Link{
			Source: edge.From,
			Target: edge.To,
			Value:  1,
		})
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"nodes": nodes,
		"links": links,
	}, getReqID(r))
}

func (s *Server) handleTodos(w http.ResponseWriter, r *http.Request) {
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

	var allTodos []map[string]interface{}

	// Helper to search and append
	searchAndAppend := func(term string, typeStr string) {
		chunks, err := project.Store.SearchChunks(r.Context(), term, 1000)
		if err != nil {
			logger.Error("Search chunks failed", map[string]interface{}{"error": err.Error()})
			return
		}

		for _, chunk := range chunks {
			lines := strings.Split(chunk.Text, "\n")
			for i, line := range lines {
				if strings.Contains(strings.ToUpper(line), term) {
					// Clean up line
					cleanLine := strings.TrimSpace(line)
					allTodos = append(allTodos, map[string]interface{}{
						"type":      typeStr,
						"file":      chunk.FilePath,
						"line":      chunk.StartLine + i,
						"content":   cleanLine,
						"file_path": chunk.FilePath, // Redundant but useful for UI
					})
				}
			}
		}
	}

	searchAndAppend("TODO", "TODO")
	searchAndAppend("FIXME", "FIXME")

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"project_id": projectID,
		"count":      len(allTodos),
		"todos":      allTodos,
	}, getReqID(r))
}
