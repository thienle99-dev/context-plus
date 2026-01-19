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
	// --- Core File & Discovery ---
	s.AddTool(h.initIndexTool(), h.HandleInitIndex)
	// Alias for project init
	initProject := h.initIndexTool()
	initProject.Name = "init_project"
	s.AddTool(initProject, h.HandleInitIndex)

	s.AddTool(h.listFilesTool(), h.HandleListFiles)
	s.AddTool(h.readFileTool(), h.HandleReadFile)
	s.AddTool(h.searchCodeTool(), h.HandleSearchCode)
	s.AddTool(h.readFileSymbolsTool(), h.HandleReadFileSymbols)
	s.AddTool(h.getArchitectureMapTool(), h.HandleGetArchitectureMap)

	// --- Relationship & Graph ---
	s.AddTool(h.getCallGraphTool(), h.HandleGetCallGraph)
	s.AddTool(h.getReverseCallGraphTool(), h.HandleGetReverseCallGraph)
	s.AddTool(h.getImportGraphTool(), h.HandleGetImportGraph)
	s.AddTool(h.getSymbolReferencesTool(), h.HandleGetSymbolReferences)
	s.AddTool(h.getSymbolDefinitionTool(), h.HandleGetSymbolDefinition)
	s.AddTool(h.findImplementationsTool(), h.HandleFindImplementations)
	s.AddTool(h.getTypeHierarchyTool(), h.HandleGetTypeHierarchy)

	// --- Dependency Analysis ---
	s.AddTool(h.analyzeUnusedImportsTool(), h.HandleAnalyzeUnusedImports)
	s.AddTool(h.detectCircularDependenciesTool(), h.HandleDetectCircularDependencies)
	s.AddTool(h.getDependencyImpactTool(), h.HandleGetDependencyImpact)

	// --- Git & History ---
	s.AddTool(h.analyzeGitHistoryTool(), h.HandleAnalyzeGitHistory)
	s.AddTool(h.getFileBlameTool(), h.HandleGetFileBlame)
	s.AddTool(h.getCommitImpactTool(), h.HandleGetCommitImpact)
	s.AddTool(h.trackCodeOwnershipTool(), h.HandleTrackCodeOwnership)
	s.AddTool(h.getFileHistoryTool(), h.HandleGetFileHistory)
	s.AddTool(h.getChangeLogTool(), h.HandleGetChangeLog)

	// --- Quality & Metrics ---
	s.AddTool(h.getCodeMetricsTool(), h.HandleGetCodeMetrics)
	s.AddTool(h.findSimilarCodeTool(), h.HandleFindSimilarCode)
	s.AddTool(h.getCloneGroupsTool(), h.HandleGetCloneGroups)
	s.AddTool(h.suggestRefactoringTool(), h.HandleSuggestRefactoring)

	// --- Coverage ---
	s.AddTool(h.importCoverageReportTool(), h.HandleImportCoverageReport)
	s.AddTool(h.getTestCoverageTool(), h.HandleGetTestCoverage)
	s.AddTool(h.findUntestedFunctionsTool(), h.HandleFindUntestedFunctions)
	s.AddTool(h.mapTestsToSourceTool(), h.HandleMapTestsToSource)

	// --- Security ---
	s.AddTool(h.scanCodeTool(), h.HandleScanCode)

	// --- Context & LLM Optimization ---
	s.AddTool(h.summarizeCodebaseTool(), h.HandleSummarizeCodebase)
	s.AddTool(h.getRelevantContextTool(), h.HandleGetRelevantContext)
	s.AddTool(h.optimizeContextForQueryTool(), h.HandleOptimizeContextForQuery)
	s.AddTool(h.compressCodeTool(), h.HandleCompressCode)
	s.AddTool(h.estimateTokenCostTool(), h.HandleEstimateTokenCost)

	// --- Code Editing ---
	s.AddTool(h.editFileTool(), h.HandleEditFile)
	s.AddTool(h.applyPatchTool(), h.HandleApplyPatch)
	s.AddTool(h.previewPatchTool(), h.HandlePreviewPatch)

	// --- Execution & Diagnostic ---
	s.AddTool(h.runTestsTool(), h.HandleRunTests)
	s.AddTool(h.runLinterTool(), h.HandleRunLinter)
	s.AddTool(h.getDiagnosticsTool(), h.HandleGetDiagnostics)
	s.AddTool(h.getHoverInfoTool(), h.HandleGetHoverInfo)
	s.AddTool(h.gotoDefinitionLSPTool(), h.HandleGotoDefinitionLSP)
	s.AddTool(h.getCompletionsTool(), h.HandleGetCompletions)

	// --- Memory Engine ---
	s.AddTool(h.checkpointMemoryTool(), h.HandleCheckpointMemory)
	s.AddTool(h.searchAdvancedMemoryTool(), h.HandleSearchAdvancedMemory)
	s.AddTool(h.getProjectTimelineTool(), h.HandleGetProjectTimeline)
	s.AddTool(h.storeMemoryTool(), h.HandleStoreMemory)
	s.AddTool(h.retrieveMemoryTool(), h.HandleRetrieveMemory)
	s.AddTool(h.searchMemoryTool(), h.HandleSearchMemory)
	s.AddTool(h.logDecisionTool(), h.HandleLogDecision)
	s.AddTool(h.getDecisionLogTool(), h.HandleGetDecisionLog)
}
