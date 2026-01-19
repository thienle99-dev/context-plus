package api

import (
	"net/http"
)

func (s *Server) handleProjects(w http.ResponseWriter, r *http.Request) {
	projects := s.manager.ListProjects()
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"projects": projects,
		"count":    len(projects),
	}, getReqID(r))
}

func (s *Server) handleProjectDetail(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Path[len("/api/projects/"):]
	if projectID == "" {
		writeError(w, http.StatusBadRequest, "Project ID required", getReqID(r))
		return
	}

	project, err := s.manager.GetProject(projectID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error(), getReqID(r))
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"id":   project.ID,
		"path": project.RootPath,
	}, getReqID(r))
}
