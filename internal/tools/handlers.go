package tools

import (
	"github.com/context-plus/server/internal/core/workspace"
	"github.com/context-plus/server/internal/embeddings"
	"github.com/context-plus/server/internal/telemetry"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ToolRegistrar abstracts the tool registration process
type ToolRegistrar interface {
	AddTool(tool *mcp.Tool, handler mcp.ToolHandler)
}

// ToolCollector collects tools into a slice
type ToolCollector struct {
	Tools []*mcp.Tool
}

func (tc *ToolCollector) AddTool(tool *mcp.Tool, handler mcp.ToolHandler) {
	tc.Tools = append(tc.Tools, tool)
}

type Handler struct {
	Manager  *workspace.Manager
	Embedder embeddings.Embedder
	Metrics  *telemetry.MetricsCollector
}

func NewHandler(m *workspace.Manager) *Handler {
	return &Handler{
		Manager: m,
		Metrics: telemetry.NewMetricsCollector(),
	}
}

// RegisterTools registers all tools with the server
// RegisterTools registers all tools with the server
func (h *Handler) RegisterTools(s ToolRegistrar) {
	h.registerCoreTools(s)
	h.registerEfficiencyTools(s)
	h.registerGraphTools(s)
	h.registerDependencyTools(s)
	h.registerHistoryTools(s)
	h.registerMetricTools(s)
	h.registerCoverageTools(s)
	h.registerSecurityTools(s)
	h.registerContextTools(s)
	h.registerEditTools(s)
	h.registerExecutionTools(s)
	h.registerMemoryTools(s)
	h.registerTelemetryTools(s)
}

// GetTools returns a list of all available tools
func (h *Handler) GetTools() []*mcp.Tool {
	collector := &ToolCollector{}
	h.RegisterTools(collector)
	return collector.Tools
}

func (h *Handler) registerCoreTools(s ToolRegistrar) {
	s.AddTool(h.initIndexTool(), h.HandleInitIndex)
	// Alias for project init
	initProject := h.initIndexTool()
	initProject.Name = "init_project"
	s.AddTool(initProject, h.HandleInitIndex)

	s.AddTool(h.listFilesTool(), h.HandleListFiles)
	s.AddTool(h.readFileTool(), h.HandleReadFile)
	s.AddTool(h.searchCodeTool(), h.HandleSearchCode)
	s.AddTool(h.getArchitectureMapTool(), h.HandleGetArchitectureMap)
	s.AddTool(h.deleteFileTool(), h.HandleDeleteFile)
	s.AddTool(h.moveFileTool(), h.HandleMoveFile)
	s.AddTool(h.createFileTool(), h.HandleCreateFile)
	s.AddTool(h.copyFileTool(), h.HandleCopyFile)
	s.AddTool(h.findFileTool(), h.HandleFindFile)
}

func (h *Handler) registerGraphTools(s ToolRegistrar) {
	s.AddTool(h.getCallGraphTool(), h.HandleGetCallGraph)
	s.AddTool(h.getReverseCallGraphTool(), h.HandleGetReverseCallGraph)
	s.AddTool(h.getImportGraphTool(), h.HandleGetImportGraph)
	s.AddTool(h.getSymbolReferencesTool(), h.HandleGetSymbolReferences)
	s.AddTool(h.getSymbolDefinitionTool(), h.HandleGetSymbolDefinition)
	s.AddTool(h.findImplementationsTool(), h.HandleFindImplementations)
	s.AddTool(h.getTypeHierarchyTool(), h.HandleGetTypeHierarchy)
}

func (h *Handler) registerDependencyTools(s ToolRegistrar) {
	s.AddTool(h.analyzeUnusedImportsTool(), h.HandleAnalyzeUnusedImports)
	s.AddTool(h.detectCircularDependenciesTool(), h.HandleDetectCircularDependencies)
	s.AddTool(h.getDependencyImpactTool(), h.HandleGetDependencyImpact)
}

func (h *Handler) registerHistoryTools(s ToolRegistrar) {
	s.AddTool(h.analyzeGitHistoryTool(), h.HandleAnalyzeGitHistory)
	s.AddTool(h.getFileBlameTool(), h.HandleGetFileBlame)
	s.AddTool(h.getCommitImpactTool(), h.HandleGetCommitImpact)
	s.AddTool(h.trackCodeOwnershipTool(), h.HandleTrackCodeOwnership)
	s.AddTool(h.getFileHistoryTool(), h.HandleGetFileHistory)
	s.AddTool(h.getChangeLogTool(), h.HandleGetChangeLog)
}

func (h *Handler) registerMetricTools(s ToolRegistrar) {
	s.AddTool(h.getCodeMetricsTool(), h.HandleGetCodeMetrics)
	s.AddTool(h.findSimilarCodeTool(), h.HandleFindSimilarCode)
	s.AddTool(h.getCloneGroupsTool(), h.HandleGetCloneGroups)
	s.AddTool(h.suggestRefactoringTool(), h.HandleSuggestRefactoring)
}

func (h *Handler) registerCoverageTools(s ToolRegistrar) {
	s.AddTool(h.importCoverageReportTool(), h.HandleImportCoverageReport)
	s.AddTool(h.getTestCoverageTool(), h.HandleGetTestCoverage)
	s.AddTool(h.findUntestedFunctionsTool(), h.HandleFindUntestedFunctions)
	s.AddTool(h.mapTestsToSourceTool(), h.HandleMapTestsToSource)
}

func (h *Handler) registerSecurityTools(s ToolRegistrar) {
	s.AddTool(h.scanCodeTool(), h.HandleScanCode)
	s.AddTool(h.detectHardcodedSecretsTool(), h.HandleDetectHardcodedSecrets)
	s.AddTool(h.checkSQLInjectionTool(), h.HandleCheckSQLInjection)
	s.AddTool(h.analyzeDependencyVulnerabilitiesTool(), h.HandleAnalyzeDependencyVulnerabilities)
	s.AddTool(h.checkLicenseComplianceTool(), h.HandleCheckLicenseCompliance)
}

func (h *Handler) registerContextTools(s ToolRegistrar) {
	s.AddTool(h.summarizeCodebaseTool(), h.HandleSummarizeCodebase)
	s.AddTool(h.getRelevantContextTool(), h.HandleGetRelevantContext)
	s.AddTool(h.optimizeContextForQueryTool(), h.HandleOptimizeContextForQuery)
	s.AddTool(h.compressCodeTool(), h.HandleCompressCode)
	s.AddTool(h.estimateTokenCostTool(), h.HandleEstimateTokenCost)
}

func (h *Handler) registerEditTools(s ToolRegistrar) {
	s.AddTool(h.editFileTool(), h.HandleEditFile)
	s.AddTool(h.applyPatchTool(), h.HandleApplyPatch)
	s.AddTool(h.previewPatchTool(), h.HandlePreviewPatch)
}

func (h *Handler) registerExecutionTools(s ToolRegistrar) {
	s.AddTool(h.runTestsTool(), h.HandleRunTests)
	s.AddTool(h.runLinterTool(), h.HandleRunLinter)
	s.AddTool(h.getDiagnosticsTool(), h.HandleGetDiagnostics)
	s.AddTool(h.getHoverInfoTool(), h.HandleGetHoverInfo)
	s.AddTool(h.gotoDefinitionLSPTool(), h.HandleGotoDefinitionLSP)
	s.AddTool(h.getCompletionsTool(), h.HandleGetCompletions)
	s.AddTool(h.renameSymbolTool(), h.HandleRenameSymbol)
}

func (h *Handler) registerMemoryTools(s ToolRegistrar) {
	s.AddTool(h.checkpointMemoryTool(), h.HandleCheckpointMemory)
	s.AddTool(h.searchAdvancedMemoryTool(), h.HandleSearchAdvancedMemory)
	s.AddTool(h.getProjectTimelineTool(), h.HandleGetProjectTimeline)
	s.AddTool(h.storeMemoryTool(), h.HandleStoreMemory)
	s.AddTool(h.retrieveMemoryTool(), h.HandleRetrieveMemory)
	s.AddTool(h.searchMemoryTool(), h.HandleSearchMemory)
	s.AddTool(h.logDecisionTool(), h.HandleLogDecision)
	s.AddTool(h.getDecisionLogTool(), h.HandleGetDecisionLog)
}

func (h *Handler) registerEfficiencyTools(s ToolRegistrar) {
	s.AddTool(h.batchExecuteToolsTool(), h.HandleBatchExecuteTools)
	s.AddTool(h.executeWorkflowTool(), h.HandleExecuteWorkflow)
	s.AddTool(h.multiFileOperationTool(), h.HandleMultiFileOperation)
	s.AddTool(h.planQueryExecutionTool(), h.HandlePlanQueryExecution)
	s.AddTool(h.suggestNextToolsTool(), h.HandleSuggestNextTools)
	s.AddTool(h.getToolStatusTool(), h.HandleGetToolStatus)
	s.AddTool(h.cacheQueryResultTool(), h.HandleCacheQueryResult)
	s.AddTool(h.chainToolResultsTool(), h.HandleChainToolResults)
	s.AddTool(h.parallelSearchTool(), h.HandleParallelSearch)
	s.AddTool(h.autoRetryWithFallbackTool(), h.HandleAutoRetryWithFallback)
	s.AddTool(h.getProjectHealthTool(), h.HandleGetProjectHealth)
	s.AddTool(h.getCachedResultTool(), h.HandleGetCachedResult)
}

func (h *Handler) registerTelemetryTools(s ToolRegistrar) {
	s.AddTool(h.getAgentMetricsTool(), h.HandleGetAgentMetrics)
	s.AddTool(h.generateRulesFromToolsTool(), h.HandleGenerateRulesFromTools)
	s.AddTool(h.getServerStatusTool(), h.HandleGetServerStatus)
}
