package api

import (
	"net/http"
	"os"

	"github.com/context-plus/server/internal/fs"
)

func (s *Server) handleFiles(w http.ResponseWriter, r *http.Request) {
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

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"project_id": projectID,
		"count":      len(files),
		"files":      files,
	}, getReqID(r))
}

func (s *Server) handleSymbols(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	filePath := r.URL.Query().Get("file_path")

	if projectID == "" {
		writeError(w, http.StatusBadRequest, "project_id required", getReqID(r))
		return
	}

	project, err := s.manager.GetProject(projectID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error(), getReqID(r))
		return
	}

	if filePath == "" {
		// Return all symbols (could be expensive)
		writeError(w, http.StatusBadRequest, "file_path required", getReqID(r))
		return
	}

	symbols, err := project.Store.GetSymbolsByFile(r.Context(), filePath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), getReqID(r))
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"project_id": projectID,
		"file_path":  filePath,
		"count":      len(symbols),
		"symbols":    symbols,
	}, getReqID(r))
}

func (s *Server) handleFileContent(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	filePath := r.URL.Query().Get("path")

	if projectID == "" || filePath == "" {
		writeError(w, http.StatusBadRequest, "project_id and path required", getReqID(r))
		return
	}

	project, err := s.manager.GetProject(projectID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error(), getReqID(r))
		return
	}

	// Normalize and validate path
	absPath, err := fs.NormalizePath(project.RootPath, filePath)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), getReqID(r))
		return
	}

	// Read file content
	content, err := os.ReadFile(absPath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), getReqID(r))
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"file_path": filePath,
		"content":   string(content),
	}, getReqID(r))
}
