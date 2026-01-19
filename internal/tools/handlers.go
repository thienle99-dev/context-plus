package tools

import (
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

// RegisterTools registers all tools with the server
func (h *Handler) RegisterTools(s *mcp.Server) {
	s.AddTool(h.initIndexTool(), h.HandleInitIndex)
	s.AddTool(h.listFilesTool(), h.HandleListFiles)
	s.AddTool(h.readFileTool(), h.HandleReadFile)
	s.AddTool(h.searchTextTool(), h.HandleSearchText)
	s.AddTool(h.readFileSymbolsTool(), h.HandleReadFileSymbols)
	s.AddTool(h.searchSemanticTool(), h.HandleSearchSemantic)
	s.AddTool(h.getCallGraphTool(), h.HandleGetCallGraph)
	s.AddTool(h.getReverseCallGraphTool(), h.HandleGetReverseCallGraph)
	s.AddTool(h.getArchitectureMapTool(), h.HandleGetArchitectureMap)
	s.AddTool(h.getFileHistoryTool(), h.HandleGetFileHistory)
	s.AddTool(h.getChangeLogTool(), h.HandleGetChangeLog)
	s.AddTool(h.getCodeMetricsTool(), h.HandleGetCodeMetrics)
	s.AddTool(h.getSymbolReferencesTool(), h.HandleGetSymbolReferences)
	s.AddTool(h.getSymbolDefinitionTool(), h.HandleGetSymbolDefinition)
	s.AddTool(h.getTypeHierarchyTool(), h.HandleGetTypeHierarchy)
	s.AddTool(h.findImplementationsTool(), h.HandleFindImplementations)

	s.AddTool(h.getImportGraphTool(), h.HandleGetImportGraph)
	s.AddTool(h.detectCircularDependenciesTool(), h.HandleDetectCircularDependencies)
	s.AddTool(h.analyzeUnusedImportsTool(), h.HandleAnalyzeUnusedImports)
	s.AddTool(h.getDependencyImpactTool(), h.HandleGetDependencyImpact)

	s.AddTool(h.findSimilarCodeTool(), h.HandleFindSimilarCode)
	s.AddTool(h.getCloneGroupsTool(), h.HandleGetCloneGroups)
	s.AddTool(h.suggestRefactoringTool(), h.HandleSuggestRefactoring)

	s.AddTool(h.analyzeGitHistoryTool(), h.HandleAnalyzeGitHistory)
	s.AddTool(h.getFileBlameTool(), h.HandleGetFileBlame)
	s.AddTool(h.getCommitImpactTool(), h.HandleGetCommitImpact)
	s.AddTool(h.trackCodeOwnershipTool(), h.HandleTrackCodeOwnership)

	s.AddTool(h.scanSecurityIssuesTool(), h.HandleScanSecurityIssues)
	s.AddTool(h.detectHardcodedSecretsTool(), h.HandleDetectHardcodedSecrets)
	s.AddTool(h.checkSQLInjectionTool(), h.HandleCheckSQLInjection)
	s.AddTool(h.analyzeDependencyVulnerabilitiesTool(), h.HandleAnalyzeDependencyVulnerabilities)
	s.AddTool(h.checkLicenseComplianceTool(), h.HandleCheckLicenseCompliance)

	s.AddTool(h.optimizeContextForQueryTool(), h.HandleOptimizeContextForQuery)
	s.AddTool(h.summarizeCodebaseTool(), h.HandleSummarizeCodebase)
	s.AddTool(h.getRelevantContextTool(), h.HandleGetRelevantContext)
	s.AddTool(h.compressCodeTool(), h.HandleCompressCode)
	s.AddTool(h.estimateTokenCostTool(), h.HandleEstimateTokenCost)

	// Code Editing Tools
	s.AddTool(h.replaceLinesCodeTool(), h.HandleReplaceLinesCode)
	s.AddTool(h.insertLinesBeforeTool(), h.HandleInsertLinesBefore)
	s.AddTool(h.insertLinesAfterTool(), h.HandleInsertLinesAfter)
	s.AddTool(h.deleteLinesTool(), h.HandleDeleteLines)
	s.AddTool(h.replaceLineMatchingPatternTool(), h.HandleReplaceLineMatchingPattern)
	s.AddTool(h.deleteLinesMatchingPatternTool(), h.HandleDeleteLinesMatchingPattern)
	s.AddTool(h.appendLinesTool(), h.HandleAppendLines)
	s.AddTool(h.prependLinesTool(), h.HandlePrependLines)
	s.AddTool(h.surroundLinesWithBlockTool(), h.HandleSurroundLinesWithBlock)
	s.AddTool(h.applyPatchTool(), h.HandleApplyPatch)
	s.AddTool(h.previewPatchTool(), h.HandlePreviewPatch)

	// Coverage Tools
	s.AddTool(h.importCoverageReportTool(), h.HandleImportCoverageReport)
	s.AddTool(h.getTestCoverageTool(), h.HandleGetTestCoverage)
	s.AddTool(h.findUntestedFunctionsTool(), h.HandleFindUntestedFunctions)
	s.AddTool(h.mapTestsToSourceTool(), h.HandleMapTestsToSource)

	// Execution Tools
	s.AddTool(h.runTestsTool(), h.HandleRunTests)
	s.AddTool(h.runLinterTool(), h.HandleRunLinter)
	s.AddTool(h.installDependenciesTool(), h.HandleInstallDependencies)
	s.AddTool(h.getDiagnosticsTool(), h.HandleGetDiagnostics)
	s.AddTool(h.getHoverInfoTool(), h.HandleGetHoverInfo)
	s.AddTool(h.gotoDefinitionLSPTool(), h.HandleGotoDefinitionLSP)
	s.AddTool(h.getCompletionsTool(), h.HandleGetCompletions)

	// Memory Tools
	s.AddTool(h.storeMemoryTool(), h.HandleStoreMemory)
	s.AddTool(h.retrieveMemoryTool(), h.HandleRetrieveMemory)
	s.AddTool(h.searchMemoryTool(), h.HandleSearchMemory)
	s.AddTool(h.logDecisionTool(), h.HandleLogDecision)
	s.AddTool(h.getDecisionLogTool(), h.HandleGetDecisionLog)
	s.AddTool(h.searchAdvancedMemoryTool(), h.HandleSearchAdvancedMemory)
	s.AddTool(h.getProjectTimelineTool(), h.HandleGetProjectTimeline)
	s.AddTool(h.checkpointMemoryTool(), h.HandleCheckpointMemory)
}
