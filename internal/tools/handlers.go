package tools

import (
	"fmt"

	"github.com/context-plus/server/internal/core/workspace"
	"github.com/context-plus/server/internal/embeddings"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Handler struct {
	Manager  *workspace.Manager
	Embedder embeddings.Embedder
}

func NewHandler(m *workspace.Manager) *Handler {
	return &Handler{Manager: m}
}

func (h *Handler) getProject(projectID string) (*workspace.Project, error) {
	if projectID == "" {
		projects := h.Manager.ListProjects()
		if len(projects) == 1 {
			return h.Manager.GetProject(projects[0])
		}
		if len(projects) == 0 {
			return nil, fmt.Errorf("no projects initialized. Run init_project first")
		}
		return nil, fmt.Errorf("multiple projects found, please specify project_id: %v", projects)
	}
	return h.Manager.GetProject(projectID)
}

// RegisterTools registers all tools with the server
func (h *Handler) RegisterTools(s *mcp.Server) {
	// core file & discovery
	s.AddTool(h.initIndexTool(), h.HandleInitIndex)
	// Alias for project init
	initProject := h.initIndexTool()
	initProject.Name = "init_project"
	s.AddTool(initProject, h.HandleInitIndex)
	s.AddTool(h.listFilesTool(), h.HandleListFiles)
	s.AddTool(h.readFileTool(), h.HandleReadFile)
	s.AddTool(h.searchTextTool(), h.HandleSearchText)
	s.AddTool(h.readFileSymbolsTool(), h.HandleReadFileSymbols)
	s.AddTool(h.getArchitectureMapTool(), h.HandleGetArchitectureMap)

	// relationship & graph
	s.AddTool(h.getCallGraphTool(), h.HandleGetCallGraph)
	s.AddTool(h.getImportGraphTool(), h.HandleGetImportGraph)
	s.AddTool(h.getSymbolReferencesTool(), h.HandleGetSymbolReferences)
	s.AddTool(h.getSymbolDefinitionTool(), h.HandleGetSymbolDefinition)
	s.AddTool(h.findImplementationsTool(), h.HandleFindImplementations)

	// git & history
	s.AddTool(h.analyzeGitHistoryTool(), h.HandleAnalyzeGitHistory)
	s.AddTool(h.getFileBlameTool(), h.HandleGetFileBlame)
	s.AddTool(h.getCommitImpactTool(), h.HandleGetCommitImpact)

	// quality & metrics
	s.AddTool(h.getCodeMetricsTool(), h.HandleGetCodeMetrics)
	s.AddTool(h.findSimilarCodeTool(), h.HandleFindSimilarCode)
	s.AddTool(h.suggestRefactoringTool(), h.HandleSuggestRefactoring)

	// security (high-level)
	s.AddTool(h.scanSecurityIssuesTool(), h.HandleScanSecurityIssues)

	// context & LLM optimization
	s.AddTool(h.summarizeCodebaseTool(), h.HandleSummarizeCodebase)
	s.AddTool(h.getRelevantContextTool(), h.HandleGetRelevantContext)
	s.AddTool(h.optimizeContextForQueryTool(), h.HandleOptimizeContextForQuery)
	s.AddTool(h.compressCodeTool(), h.HandleCompressCode)

	// code editing
	s.AddTool(h.replaceLinesCodeTool(), h.HandleReplaceLinesCode)
	s.AddTool(h.applyPatchTool(), h.HandleApplyPatch)
	s.AddTool(h.previewPatchTool(), h.HandlePreviewPatch)

	// execution & diagnostic
	s.AddTool(h.runTestsTool(), h.HandleRunTests)
	s.AddTool(h.runLinterTool(), h.HandleRunLinter)
	s.AddTool(h.getDiagnosticsTool(), h.HandleGetDiagnostics)
	s.AddTool(h.getHoverInfoTool(), h.HandleGetHoverInfo)
	s.AddTool(h.gotoDefinitionLSPTool(), h.HandleGotoDefinitionLSP)

	// memory engine
	s.AddTool(h.checkpointMemoryTool(), h.HandleCheckpointMemory)
	s.AddTool(h.searchAdvancedMemoryTool(), h.HandleSearchAdvancedMemory)
	s.AddTool(h.getProjectTimelineTool(), h.HandleGetProjectTimeline)
	s.AddTool(h.storeMemoryTool(), h.HandleStoreMemory)
	s.AddTool(h.retrieveMemoryTool(), h.HandleRetrieveMemory)
	s.AddTool(h.logDecisionTool(), h.HandleLogDecision)
	s.AddTool(h.getDecisionLogTool(), h.HandleGetDecisionLog)
}
