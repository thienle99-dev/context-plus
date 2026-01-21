package api

const dashboardHTML = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Context Plus Dashboard</title>
    <!-- Fonts -->
    <link href="https://fonts.googleapis.com/css2?family=Outfit:wght@300;400;500;600;700&family=JetBrains+Mono:wght@400;500&display=swap" rel="stylesheet">
    <!-- Vue 3 -->
    <script src="https://unpkg.com/vue@3/dist/vue.global.js"></script>
    <!-- Chart.js -->
    <script src="https://cdn.jsdelivr.net/npm/chart.js"></script>
    <!-- D3.js -->
    <script src="https://d3js.org/d3.v7.min.js"></script>
    <!-- Highlight.js -->
    <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/highlight.js/11.9.0/styles/atom-one-dark.min.css">
    <script src="https://cdnjs.cloudflare.com/ajax/libs/highlight.js/11.9.0/highlight.min.js"></script>
    <script src="https://cdnjs.cloudflare.com/ajax/libs/highlight.js/11.9.0/languages/go.min.js"></script>
    <script src="https://cdnjs.cloudflare.com/ajax/libs/highlight.js/11.9.0/languages/javascript.min.js"></script>
    <script src="https://cdnjs.cloudflare.com/ajax/libs/highlight.js/11.9.0/languages/typescript.min.js"></script>
    
    <style>
        :root {
            --primary: #6366f1;
            --primary-dark: #4f46e5;
            --secondary: #ec4899;
            --bg: #f8fafc;
            --surface: #ffffff;
            --text: #1e293b;
            --text-light: #64748b;
            --border: #e2e8f0;
            --code-bg: #282c34;
        }
        
        * { margin: 0; padding: 0; box-sizing: border-box; }
        
        body {
            font-family: 'Outfit', sans-serif;
            background: var(--bg);
            color: var(--text);
            height: 100vh;
            display: flex;
            flex-direction: column;
            overflow: hidden;
        }

        /* App Layout */
        #app {
            display: flex;
            flex-direction: column;
            height: 100%;
        }

        /* Navbar */
        .navbar {
            background: var(--surface);
            height: 60px;
            border-bottom: 1px solid var(--border);
            display: flex;
            align-items: center;
            justify-content: space-between;
            padding: 0 20px;
            flex-shrink: 0;
            z-index: 10;
        }

        .brand {
            font-size: 1.25em;
            font-weight: 700;
            background: linear-gradient(135deg, var(--primary), var(--secondary));
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            display: flex;
            align-items: center;
            gap: 10px;
        }

        .nav-items { display: flex; gap: 20px; }
        
        .nav-item {
            cursor: pointer;
            padding: 8px 12px;
            border-radius: 6px;
            font-weight: 500;
            color: var(--text-light);
            transition: all 0.2s;
        }
        
        .nav-item:hover, .nav-item.active {
            background: #e0e7ff;
            color: var(--primary);
        }

        /* Insights Styles */
        .insights-view { padding: 30px; overflow-y: auto; }
        
        .insight-header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 25px;
        }
        
        .insight-header h2 {
            font-size: 1.5em;
            color: var(--text);
        }
        
        .insight-tabs {
            display: flex;
            gap: 10px;
            background: var(--surface);
            padding: 5px;
            border-radius: 10px;
            border: 1px solid var(--border);
        }
        
        .insight-tab {
            padding: 8px 16px;
            border-radius: 6px;
            cursor: pointer;
            font-weight: 500;
            color: var(--text-light);
            transition: all 0.2s;
        }
        
        .insight-tab:hover { background: #f1f5f9; }
        .insight-tab.active { background: var(--primary); color: white; }
        
        .summary-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
            gap: 15px;
            margin-bottom: 25px;
        }
        
        .summary-card {
            background: var(--surface);
            border-radius: 12px;
            padding: 20px;
            border: 1px solid var(--border);
            transition: transform 0.2s, box-shadow 0.2s;
        }
        
        .summary-card:hover {
            transform: translateY(-2px);
            box-shadow: 0 4px 12px rgba(0,0,0,0.05);
        }
        
        .summary-card.danger { border-left: 4px solid #ef4444; }
        .summary-card.warning { border-left: 4px solid #f59e0b; }
        .summary-card.success { border-left: 4px solid #10b981; }
        .summary-card.info { border-left: 4px solid var(--primary); }
        
        .summary-value {
            font-size: 2em;
            font-weight: 700;
            line-height: 1;
        }
        
        .summary-value.danger { color: #ef4444; }
        .summary-value.warning { color: #f59e0b; }
        .summary-value.success { color: #10b981; }
        .summary-value.info { color: var(--primary); }
        
        .summary-label {
            font-size: 0.85em;
            color: var(--text-light);
            margin-top: 5px;
        }
        
        .issue-list {
            background: var(--surface);
            border-radius: 12px;
            border: 1px solid var(--border);
            overflow: hidden;
        }
        
        .issue-item {
            padding: 15px 20px;
            border-bottom: 1px solid var(--border);
            display: flex;
            align-items: flex-start;
            gap: 15px;
            cursor: pointer;
            transition: background 0.2s;
        }
        
        .issue-item:hover { background: #f8fafc; }
        .issue-item:last-child { border-bottom: none; }
        
        .issue-icon {
            width: 36px;
            height: 36px;
            border-radius: 8px;
            display: flex;
            align-items: center;
            justify-content: center;
            font-size: 1.2em;
            flex-shrink: 0;
        }
        
        .issue-icon.high { background: #fee2e2; }
        .issue-icon.medium { background: #fef3c7; }
        .issue-icon.low { background: #d1fae5; }
        
        .issue-content { flex: 1; min-width: 0; }
        
        .issue-title {
            font-weight: 600;
            color: var(--text);
            margin-bottom: 4px;
        }
        
        .issue-desc {
            font-size: 0.85em;
            color: var(--text-light);
            margin-bottom: 6px;
        }
        
        .issue-meta {
            display: flex;
            gap: 15px;
            font-size: 0.8em;
            color: var(--text-light);
        }
        
        .issue-badge {
            display: inline-block;
            padding: 2px 8px;
            border-radius: 4px;
            font-size: 0.75em;
            font-weight: 600;
            text-transform: uppercase;
        }
        
        .issue-badge.high { background: #fee2e2; color: #991b1b; }
        .issue-badge.medium { background: #fef3c7; color: #92400e; }
        .issue-badge.low { background: #d1fae5; color: #065f46; }
        
        .clone-group {
            background: var(--surface);
            border-radius: 12px;
            border: 1px solid var(--border);
            margin-bottom: 15px;
            overflow: hidden;
        }
        
        .clone-header {
            padding: 15px 20px;
            background: #f8fafc;
            border-bottom: 1px solid var(--border);
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        
        .clone-files {
            padding: 10px 20px;
        }
        
        .clone-file {
            padding: 8px 0;
            border-bottom: 1px solid #f1f5f9;
            font-size: 0.9em;
            display: flex;
            justify-content: space-between;
        }
        
        .clone-file:last-child { border-bottom: none; }
        
        .complexity-bar {
            display: flex;
            align-items: center;
            gap: 10px;
            padding: 10px 0;
            border-bottom: 1px solid #f1f5f9;
        }
        
        .complexity-bar:last-child { border-bottom: none; }
        
        .complexity-name {
            width: 250px;
            font-size: 0.9em;
            white-space: nowrap;
            overflow: hidden;
            text-overflow: ellipsis;
        }
        
        .complexity-meter {
            flex: 1;
            height: 8px;
            background: #e2e8f0;
            border-radius: 4px;
            overflow: hidden;
        }
        
        .complexity-fill {
            height: 100%;
            border-radius: 4px;
            transition: width 0.3s ease;
        }
        
        .complexity-fill.high { background: linear-gradient(90deg, #f59e0b, #ef4444); }
        .complexity-fill.medium { background: linear-gradient(90deg, #10b981, #f59e0b); }
        .complexity-fill.low { background: linear-gradient(90deg, #6366f1, #10b981); }
        
        .complexity-value {
            width: 50px;
            text-align: right;
            font-weight: 600;
            font-size: 0.9em;
        }
        
        .empty-state {
            text-align: center;
            padding: 60px 20px;
            color: var(--text-light);
        }
        
        .empty-state-icon {
            font-size: 3em;
            margin-bottom: 15px;
            opacity: 0.5;
        }

        .status-indicator {
            width: 10px;
            height: 10px;
            border-radius: 50%;
            background: var(--text-light);
        }
        .status-indicator.connected { background: #10b981; }

        /* Main Container */
        .main-container {
            display: flex;
            flex: 1;
            overflow: hidden;
        }

        /* Sidebar (Explorer/Search) */
        .sidebar {
            width: 350px;
            background: var(--surface);
            border-right: 1px solid var(--border);
            display: flex;
            flex-direction: column;
            flex-shrink: 0;
        }

        .sidebar-header {
            padding: 15px;
            border-bottom: 1px solid var(--border);
        }

        .search-box {
            width: 100%;
            padding: 8px 12px;
            border: 1px solid var(--border);
            border-radius: 6px;
            font-family: inherit;
        }
        .search-box:focus { outline: 1px solid var(--primary); border-color: var(--primary); }

        .sidebar-content {
            flex: 1;
            overflow-y: auto;
            padding: 10px 0;
        }

        /* Tree View */
        .tree-node {
            font-size: 0.9em;
            cursor: pointer;
            user-select: none;
        }

        .tree-content {
            padding: 4px 10px;
            display: flex;
            align-items: center;
            gap: 6px;
            white-space: nowrap;
            overflow: hidden;
            text-overflow: ellipsis;
        }

        .tree-content:hover { background: #f1f5f9; }
        .tree-content.selected { background: #e0e7ff; color: var(--primary); }

        .tree-indent { margin-left: 14px; border-left: 1px solid #f1f5f9; }

        .icon { opacity: 0.7; font-size: 1.1em; }

        /* Content Area (Dashboard/Code) */
        .content-area {
            flex: 1;
            background: var(--bg);
            overflow-y: auto;
            position: relative;
            display: flex;
            flex-direction: column;
        }

        /* Dashboard Grid */
        .dashboard-view { padding: 30px; }

        .grid {
            display: grid;
            grid-template-columns: repeat(12, 1fr);
            gap: 20px;
            margin-bottom: 20px;
        }

        .col-3 { grid-column: span 3; }
        .col-4 { grid-column: span 4; }
        .col-6 { grid-column: span 6; }
        .col-8 { grid-column: span 8; }
        .col-12 { grid-column: span 12; }

        .card {
            background: var(--surface);
            border-radius: 12px;
            padding: 20px;
            box-shadow: 0 2px 4px rgba(0,0,0,0.03);
            border: 1px solid var(--border);
        }

        .metric-val { font-size: 2.5em; font-weight: 700; color: var(--text); line-height: 1.1; }
        .metric-label { font-size: 0.9em; color: var(--text-light); margin-top: 5px; }

        /* Code Viewer */
        .code-view {
            flex: 1;
            background: var(--code-bg);
            color: #abb2bf;
            overflow: hidden;
            display: flex;
            flex-direction: column;
        }

        .file-tabs {
            background: #21252b;
            display: flex;
            overflow-x: auto;
        }
        
        .file-tab {
            padding: 10px 20px;
            background: #21252b;
            color: #9da5b4;
            cursor: pointer;
            border-right: 1px solid #181a1f;
            display: flex;
            align-items: center;
            gap: 8px;
            font-size: 0.9em;
            max-width: 200px;
        }
        
        .file-tab.active { background: var(--code-bg); color: #fff; border-top: 2px solid var(--primary); }
        .file-tab:hover { color: #fff; background: #2c313a; }
        .tab-close { opacity: 0; font-size: 0.9em; border-radius: 50%; padding: 2px; }
        .file-tab:hover .tab-close { opacity: 1; }
        .tab-close:hover { background: rgba(255,255,255,0.2); }

        .code-scroller { flex: 1; overflow: auto; padding: 20px; font-family: 'JetBrains Mono', monospace; font-size: 14px; }
        
        /* Loading Overlay */
        .loading {
            position: absolute; top: 0; left: 0; right: 0; bottom: 0;
            background: rgba(255,255,255,0.8);
            display: flex; align-items: center; justify-content: center; z-index: 50;
        }

        /* Search Results in Sidebar */
        .search-result {
            padding: 10px 15px;
            border-bottom: 1px solid var(--border);
            cursor: pointer;
        }
        .search-result:hover { background: #f8fafc; }
        .res-path { font-weight: 600; font-size: 0.9em; margin-bottom: 4px; color: var(--primary); }
        .res-ctx { font-size: 0.85em; color: var(--text-light); }
        .res-match { background: #fef08a; padding: 0 2px; }

        [v-cloak] { display: none; }
    </style>
</head>
<body>
    <div id="app" v-cloak>
        <div class="navbar">
            <div class="brand">
                <span>Context Plus</span>
                <span style="font-size: 0.8em; opacity: 0.6; font-weight: 400;">v0.2</span>
            </div>
            <div class="nav-items">
                <div class="nav-item" :class="{active: view === 'dashboard'}" @click="view = 'dashboard'">Dashboard</div>
                <div class="nav-item" :class="{active: view === 'insights'}" @click="view = 'insights'; loadInsights()">Insights</div>
                <div class="nav-item" :class="{active: view === 'code'}" @click="view = 'code'">Code</div>
            </div>
            <div class="nav-items" style="gap: 10px;">
                <select v-model="projectId" @change="loadProject" class="search-box" style="width: 150px;">
                    <option value="" disabled>Select Project</option>
                    <option v-for="p in projects" :key="p" :value="p">{{ p }}</option>
                </select>
                <button @click="loadProject" style="background: none; border: none; cursor: pointer;">🔄</button>
                <div class="status-indicator" :class="{connected: connected}" :title="connected ? 'Connected' : 'Disconnected'"></div>
            </div>
        </div>

        <div class="main-container">
            <!-- Sidebar -->
            <div class="sidebar" v-if="view === 'code'">
                <div class="sidebar-header">
                    <input v-model="searchQuery" @input="handleSearch" placeholder="Search files & symbols..." class="search-box">
                </div>
                <div class="sidebar-content">
                    <div v-if="searchQuery" style="padding: 10px;">
                        <div v-if="isSearching" style="text-align: center; color: #666;">Searching...</div>
                        <div v-else-if="searchResults.length === 0" style="text-align: center; color: #666;">No results</div>
                        <div v-else class="search-results">
                            <div v-for="res in searchResults" class="search-result" @click="openFile(res.path)">
                                <div class="res-path">{{ formatPath(res.path) }}</div>
                                <div class="res-ctx">{{ res.type }} • Line {{ res.line || 1 }}</div>
                            </div>
                        </div>
                    </div>
                    <!-- File Tree -->
                    <div v-else style="padding-top: 5px;">
                        <file-tree-node v-for="node in fileTree" :key="node.path" :node="node" :level="0" @open="openFile"></file-tree-node>
                        <div v-if="fileTree.length === 0 && !loading" style="text-align: center; color: #999; padding: 20px;">No files indexed</div>
                    </div>
                </div>
            </div>

            <!-- Content -->
            <div class="content-area">
                <div v-if="loading" class="loading"><div>Loading properties...</div></div>

                <!-- Dashboard View -->
                <div v-if="view === 'dashboard'" class="dashboard-view">
                    <div class="grid">
                        <div class="card col-3">
                            <div class="metric-val">{{ metrics.total_files || 0 }}</div>
                            <div class="metric-label">Indexed Files</div>
                        </div>
                        <div class="card col-3">
                            <div class="metric-val">{{ formatNumber(metrics.total_loc) }}</div>
                            <div class="metric-label">Lines of Code</div>
                        </div>
                        <div class="card col-3">
                            <div class="metric-val">{{ (metrics.average_complexity || 0).toFixed(1) }}</div>
                            <div class="metric-label">Avg. Complexity</div>
                        </div>
                        <div class="card col-3">
                            <div class="metric-val">{{ Object.keys(metrics.languages || {}).length }}</div>
                            <div class="metric-label">Languages</div>
                        </div>
                    </div>

                    <div class="grid">
                        <div class="card col-8">
                            <h3 style="margin-bottom: 15px;">Dependency Graph</h3>
                            <div id="dependency-graph" style="width: 100%; height: 400px;"></div>
                        </div>
                        <div class="card col-4">
                            <h3 style="margin-bottom: 15px;">Language Distribution</h3>
                            <div style="height: 300px;"><canvas id="langChart"></canvas></div>
                        </div>
                    </div>
                    
                    <div class="grid">
                        <div class="card col-6">
                             <h3 style="margin-bottom: 15px;">Complexity Heatmap</h3>
                             <div id="heatmap-container" style="max-height: 250px; overflow-y: auto;"></div>
                        </div>
                        <div class="card col-6">
                             <h3 style="margin-bottom: 15px;">Pending Todos ({{ todos.length }})</h3>
                             <div class="todo-list" style="max-height: 250px; overflow-y: auto;">
                                <div v-for="t in todos" style="padding: 8px 0; border-bottom: 1px solid #f1f5f9; cursor: pointer;" @click="openFile(t.file_path); activeFile = t.file_path; view = 'code'">
                                    <div style="font-weight: 600; font-size: 0.9em; color: var(--primary);">{{ t.file }} : {{ t.line }}</div>
                                    <div style="font-size: 0.85em; color: #666; font-family: monospace;">{{ t.content }}</div>
                                </div>
                                <div v-if="todos.length === 0" style="text-align: center; color: #999; padding: 20px;">No TODOs found 🎉</div>
                             </div>
                        </div>
                    </div>
                </div>

                <!-- Insights View -->
                <div v-if="view === 'insights'" class="insights-view">
                    <div class="insight-header">
                        <h2>Code Insights</h2>
                        <div class="insight-tabs">
                            <div class="insight-tab" :class="{active: insightTab === 'summary'}" @click="insightTab = 'summary'">Summary</div>
                            <div class="insight-tab" :class="{active: insightTab === 'security'}" @click="insightTab = 'security'; loadSecurityInsights()">Security</div>
                            <div class="insight-tab" :class="{active: insightTab === 'duplication'}" @click="insightTab = 'duplication'; loadDuplicationInsights()">Duplication</div>
                            <div class="insight-tab" :class="{active: insightTab === 'complexity'}" @click="insightTab = 'complexity'; loadComplexityInsights()">Complexity</div>
                        </div>
                    </div>

                    <!-- Summary Tab -->
                    <div v-if="insightTab === 'summary'">
                        <div class="summary-grid">
                            <div class="summary-card danger">
                                <div class="summary-value danger">{{ insightsSummary.security_issues || 0 }}</div>
                                <div class="summary-label">Security Issues</div>
                            </div>
                            <div class="summary-card warning">
                                <div class="summary-value warning">{{ insightsSummary.secrets_detected || 0 }}</div>
                                <div class="summary-label">Secrets Detected</div>
                            </div>
                            <div class="summary-card info">
                                <div class="summary-value info">{{ insightsSummary.clone_groups || 0 }}</div>
                                <div class="summary-label">Clone Groups</div>
                            </div>
                            <div class="summary-card warning">
                                <div class="summary-value warning">{{ insightsSummary.duplicate_lines || 0 }}</div>
                                <div class="summary-label">Duplicate Lines</div>
                            </div>
                            <div class="summary-card success">
                                <div class="summary-value success">{{ insightsSummary.refactor_opportunities || 0 }}</div>
                                <div class="summary-label">Refactor Opportunities</div>
                            </div>
                            <div class="summary-card" :class="insightsSummary.high_complexity_files > 5 ? 'danger' : 'info'">
                                <div class="summary-value" :class="insightsSummary.high_complexity_files > 5 ? 'danger' : 'info'">{{ insightsSummary.high_complexity_files || 0 }}</div>
                                <div class="summary-label">High Complexity Files</div>
                            </div>
                        </div>

                        <div class="grid">
                            <div class="card col-6">
                                <h3 style="margin-bottom: 15px;">Security by Severity</h3>
                                <div style="display: flex; gap: 20px; align-items: center;">
                                    <div style="text-align: center; flex: 1;">
                                        <div style="font-size: 2em; font-weight: 700; color: #ef4444;">{{ insightsSummary.high_severity || 0 }}</div>
                                        <div style="font-size: 0.85em; color: var(--text-light);">High</div>
                                    </div>
                                    <div style="text-align: center; flex: 1;">
                                        <div style="font-size: 2em; font-weight: 700; color: #f59e0b;">{{ insightsSummary.medium_severity || 0 }}</div>
                                        <div style="font-size: 0.85em; color: var(--text-light);">Medium</div>
                                    </div>
                                    <div style="text-align: center; flex: 1;">
                                        <div style="font-size: 2em; font-weight: 700; color: #10b981;">{{ insightsSummary.low_severity || 0 }}</div>
                                        <div style="font-size: 0.85em; color: var(--text-light);">Low</div>
                                    </div>
                                </div>
                            </div>
                            <div class="card col-6">
                                <h3 style="margin-bottom: 15px;">Code Health Score</h3>
                                <div style="display: flex; align-items: center; gap: 20px;">
                                    <div style="font-size: 3em; font-weight: 700;" :style="{color: healthScore >= 70 ? '#10b981' : healthScore >= 40 ? '#f59e0b' : '#ef4444'}">{{ healthScore }}</div>
                                    <div style="flex: 1;">
                                        <div style="height: 12px; background: #e2e8f0; border-radius: 6px; overflow: hidden;">
                                            <div :style="{width: healthScore + '%', height: '100%', background: healthScore >= 70 ? '#10b981' : healthScore >= 40 ? '#f59e0b' : '#ef4444', borderRadius: '6px'}"></div>
                                        </div>
                                        <div style="font-size: 0.85em; color: var(--text-light); margin-top: 5px;">
                                            {{ healthScore >= 70 ? 'Good - Minor improvements recommended' : healthScore >= 40 ? 'Fair - Some issues need attention' : 'Needs Work - Critical issues found' }}
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>

                    <!-- Security Tab -->
                    <div v-if="insightTab === 'security'">
                        <div v-if="securityInsights.issues && securityInsights.issues.length > 0" class="issue-list">
                            <div v-for="issue in securityInsights.issues" :key="issue.file_path + issue.line" class="issue-item" @click="openFile(issue.file_path)">
                                <div class="issue-icon" :class="issue.severity">
                                    {{ issue.severity === 'high' ? '🔴' : issue.severity === 'medium' ? '🟡' : '🟢' }}
                                </div>
                                <div class="issue-content">
                                    <div class="issue-title">{{ issue.type.replace('_', ' ').toUpperCase() }}</div>
                                    <div class="issue-desc">{{ issue.description }}</div>
                                    <div class="issue-meta">
                                        <span>{{ formatPath(issue.file_path) }}</span>
                                        <span>Line {{ issue.line }}</span>
                                        <span class="issue-badge" :class="issue.severity">{{ issue.severity }}</span>
                                    </div>
                                </div>
                            </div>
                        </div>
                        <div v-else class="empty-state">
                            <div class="empty-state-icon">🛡️</div>
                            <div>No security issues found. Great job!</div>
                        </div>

                        <div v-if="securityInsights.secrets && securityInsights.secrets.length > 0" style="margin-top: 25px;">
                            <h3 style="margin-bottom: 15px;">Detected Secrets</h3>
                            <div class="issue-list">
                                <div v-for="secret in securityInsights.secrets" :key="secret.file_path + secret.line" class="issue-item" @click="openFile(secret.file_path)">
                                    <div class="issue-icon high">🔑</div>
                                    <div class="issue-content">
                                        <div class="issue-title">{{ secret.secret_type }}</div>
                                        <div class="issue-desc" style="font-family: monospace;">{{ secret.match }}</div>
                                        <div class="issue-meta">
                                            <span>{{ formatPath(secret.file_path) }}</span>
                                            <span>Line {{ secret.line }}</span>
                                            <span class="issue-badge" :class="secret.confidence">{{ secret.confidence }}</span>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>

                    <!-- Duplication Tab -->
                    <div v-if="insightTab === 'duplication'">
                        <div class="summary-grid" style="margin-bottom: 25px;">
                            <div class="summary-card info">
                                <div class="summary-value info">{{ duplicationInsights.clone_groups_count || 0 }}</div>
                                <div class="summary-label">Clone Groups</div>
                            </div>
                            <div class="summary-card warning">
                                <div class="summary-value warning">{{ duplicationInsights.total_duplicate_lines || 0 }}</div>
                                <div class="summary-label">Duplicate Lines</div>
                            </div>
                            <div class="summary-card success">
                                <div class="summary-value success">{{ duplicationInsights.refactor_count || 0 }}</div>
                                <div class="summary-label">Refactor Opportunities</div>
                            </div>
                        </div>

                        <div v-if="duplicationInsights.clone_groups && duplicationInsights.clone_groups.length > 0">
                            <h3 style="margin-bottom: 15px;">Clone Groups</h3>
                            <div v-for="group in duplicationInsights.clone_groups.slice(0, 10)" :key="group.id" class="clone-group">
                                <div class="clone-header">
                                    <div>
                                        <strong>{{ group.id }}</strong>
                                        <span style="margin-left: 10px; color: var(--text-light);">{{ group.clone_count }} clones • {{ group.line_count }} lines each</span>
                                    </div>
                                    <span class="issue-badge" :class="group.clone_type === 'exact' ? 'high' : 'medium'">{{ group.clone_type }}</span>
                                </div>
                                <div class="clone-files">
                                    <div v-for="clone in group.clones.slice(0, 5)" :key="clone.file_path + clone.start_line" class="clone-file" @click="openFile(clone.file_path)" style="cursor: pointer;">
                                        <span>{{ formatPath(clone.file_path) }}</span>
                                        <span style="color: var(--text-light);">Lines {{ clone.start_line }}-{{ clone.end_line }}</span>
                                    </div>
                                    <div v-if="group.clones.length > 5" style="padding: 8px 0; color: var(--text-light); font-size: 0.85em;">
                                        + {{ group.clones.length - 5 }} more locations
                                    </div>
                                </div>
                            </div>
                        </div>
                        <div v-else class="empty-state">
                            <div class="empty-state-icon">📋</div>
                            <div>No significant code duplication detected.</div>
                        </div>
                    </div>

                    <!-- Complexity Tab -->
                    <div v-if="insightTab === 'complexity'">
                        <div class="summary-grid" style="margin-bottom: 25px;">
                            <div class="summary-card danger">
                                <div class="summary-value danger">{{ complexityInsights.high_complexity || 0 }}</div>
                                <div class="summary-label">High Complexity</div>
                            </div>
                            <div class="summary-card warning">
                                <div class="summary-value warning">{{ complexityInsights.medium_complexity || 0 }}</div>
                                <div class="summary-label">Medium Complexity</div>
                            </div>
                            <div class="summary-card success">
                                <div class="summary-value success">{{ complexityInsights.low_complexity || 0 }}</div>
                                <div class="summary-label">Low Complexity</div>
                            </div>
                            <div class="summary-card info">
                                <div class="summary-value info">{{ (complexityInsights.average || 0).toFixed(1) }}</div>
                                <div class="summary-label">Average Complexity</div>
                            </div>
                        </div>

                        <div v-if="complexityInsights.files && complexityInsights.files.length > 0" class="card">
                            <h3 style="margin-bottom: 15px;">Files by Complexity</h3>
                            <div style="max-height: 400px; overflow-y: auto;">
                                <div v-for="file in sortedComplexityFiles.slice(0, 30)" :key="file.path" class="complexity-bar" @click="openFile(file.path)" style="cursor: pointer;">
                                    <div class="complexity-name" :title="file.path">{{ getFileName(file.path) }}</div>
                                    <div class="complexity-meter">
                                        <div class="complexity-fill" :class="file.risk" :style="{width: Math.min(file.complexity / maxComplexity * 100, 100) + '%'}"></div>
                                    </div>
                                    <div class="complexity-value" :style="{color: file.risk === 'high' ? '#ef4444' : file.risk === 'medium' ? '#f59e0b' : '#10b981'}">{{ file.complexity }}</div>
                                </div>
                            </div>
                        </div>
                        <div v-else class="empty-state">
                            <div class="empty-state-icon">📊</div>
                            <div>No complexity data available.</div>
                        </div>
                    </div>
                </div>

                <!-- Code View -->
                <div v-if="view === 'code'" class="code-view">
                    <div class="file-tabs" v-if="openFiles.length > 0">
                        <div v-for="file in openFiles" 
                             class="file-tab" 
                             :class="{active: activeFile === file.path}"
                             @click="activeFile = file.path">
                            <span>{{ getFileName(file.path) }}</span>
                            <span class="tab-close" @click.stop="closeFile(file.path)">×</span>
                        </div>
                    </div>
                    <div class="code-scroller" v-if="activeFileContent">
                        <pre><code ref="codeBlock" class="hljs">{{ activeFileContent }}</code></pre>
                    </div>
                    <div v-else style="display: flex; align-items: center; justify-content: center; height: 100%; color: #5c6370;">
                        Select a file to view code
                    </div>
                </div>
            </div>
        </div>
    </div>

    <!-- File Tree Component Template -->
    <template id="file-tree-node-template">
        <div class="tree-node">
            <div class="tree-content" @click="handleClick" :class="{selected: isSelected}">
                <span class="tree-indent" :style="{width: (level * 10) + 'px'}"></span>
                <span class="icon">{{ node.children ? (isOpen ? '📂' : '📁') : '📄' }}</span>
                <span>{{ node.name }}</span>
            </div>
            <div v-if="node.children && isOpen">
                <file-tree-node v-for="child in node.children" :key="child.path" :node="child" :level="level + 1" @open="$emit('open', $event)"></file-tree-node>
            </div>
        </div>
    </template>

    <script>
        const { createApp, ref, onMounted, computed, watch, nextTick } = Vue;

        // Tree Component
        const FileTreeNode = {
            template: '#file-tree-node-template',
            props: ['node', 'level'],
            emits: ['open'],
            setup(props, { emit }) {
                const isOpen = ref(false);
                const isSelected = ref(false); // Simplified selection state

                const handleClick = () => {
                    if (props.node.children) {
                        isOpen.value = !isOpen.value;
                    } else {
                        emit('open', props.node.path);
                    }
                };

                return { isOpen, isSelected, handleClick };
            }
        };

        createApp({
            components: { FileTreeNode },
            setup() {
                const view = ref('dashboard');
                const projectId = ref('context-plus'); // Default, will be updated if projects exist
                const projects = ref([]);
                const loading = ref(false);
                const connected = ref(false);
                const metrics = ref({});
                const todos = ref([]);
                const logs = ref([]);
                const auditLogs = ref([]);
                const logFilter = ref('');
                const logLevel = ref('');
                
                // Insights State
                const insightTab = ref('summary');
                const insightsSummary = ref({});
                const securityInsights = ref({});
                const duplicationInsights = ref({});
                const complexityInsights = ref({});
                
                // Code Browser State
                const rawFiles = ref([]);
                const fileTree = computed(() => buildFileTree(rawFiles.value));
                const openFiles = ref([]);
                const activeFile = ref(null);
                const searchQuery = ref('');
                const searchResults = ref([]);
                const isSearching = ref(false);

                // Derived State
                const activeFileContent = computed(() => {
                    const f = openFiles.value.find(f => f.path === activeFile.value);
                    return f ? f.content : null;
                });

                // Helpers
                const getFileName = (path) => path.split(/[\\\\/]/).pop();
                const formatPath = (path) => path.length > 40 ? '...'+path.slice(-37) : path;
                const formatNumber = (n) => (n||0).toLocaleString();
                const formatTime = (t) => new Date(t).toLocaleTimeString();

                // Actions
                const loadProject = async () => {
                    if (!projectId.value) return;
                    loading.value = true;
                    // Reset
                    metrics.value = {};
                    rawFiles.value = [];
                    
                    await Promise.all([fetchMetrics(), fetchFiles(), fetchTodos(), loadAuditLogs()]);
                    if(view.value === 'dashboard') {
                        renderDependencyGraph();
                        renderHeatmap();
                    }
                    loading.value = false;
                };

                const fetchProjects = async () => {
                    try {
                        const res = await fetch('/api/projects');
                        if (res.ok) {
                            const data = await res.json();
                            projects.value = data.projects || [];
                            // If current projectId is not in list and list has items, select first
                            if (projects.value.length > 0 && !projects.value.includes(projectId.value)) {
                                projectId.value = projects.value[0];
                                loadProject();
                            }
                        }
                    } catch (e) {
                        console.error("Failed to fetch projects", e);
                    }
                };

                const fetchMetrics = async () => {
                    try {
                        const res = await fetch('/api/metrics?project_id=' + projectId.value);
                        if(res.ok) {
                            metrics.value = await res.json();
                            renderCharts();
                        }
                    } catch(e) {}
                };

                const fetchFiles = async () => {
                    try {
                        const res = await fetch('/api/files?project_id=' + projectId.value);
                        if(res.ok) {
                            const data = await res.json();
                            rawFiles.value = data.files || [];
                        }
                    } catch(e) {}
                };

                const fetchTodos = async () => {
                    try {
                        const res = await fetch('/api/todos?project_id=' + projectId.value);
                        if(res.ok) {
                            const data = await res.json();
                            todos.value = data.todos || [];
                        }
                    } catch(e) {}
                };

                const openFile = async (path) => {
                    // Check if already open
                    const existing = openFiles.value.find(f => f.path === path);
                    if (existing) {
                        activeFile.value = path;
                        view.value = 'code';
                        return;
                    }

                    loading.value = true;
                    try {
                        const res = await fetch('/api/files/content?project_id=' + projectId.value + '&path=' + encodeURIComponent(path));
                        if (res.ok) {
                            const data = await res.json();
                            openFiles.value.push({ path, content: data.content });
                            activeFile.value = path;
                            view.value = 'code'; // Switch view
                        }
                    } catch(e) { console.error(e); }
                    loading.value = false;
                };

                const closeFile = (path) => {
                    const idx = openFiles.value.findIndex(f => f.path === path);
                    if (idx > -1) {
                        openFiles.value.splice(idx, 1);
                        if (activeFile.value === path) {
                            activeFile.value = openFiles.value.length ? openFiles.value[openFiles.value.length-1].path : null;
                        }
                    }
                };

                let searchTimeout;
                const handleSearch = () => {
                    if (!searchQuery.value) { searchResults.value = []; return; }
                    isSearching.value = true;
                    clearTimeout(searchTimeout);
                    searchTimeout = setTimeout(async () => {
                        try {
                            const res = await fetch('/api/search?project_id=' + projectId.value + '&q=' + encodeURIComponent(searchQuery.value));
                            if (res.ok) {
                                const data = await res.json();
                                searchResults.value = data.results || [];
                            }
                        } catch(e) {}
                        isSearching.value = false;
                    }, 300);
                };

                const loadLogs = async () => {
                    try {
                        let url = '/api/logs?limit=50';
                        if (logFilter.value) url += '&q=' + encodeURIComponent(logFilter.value);
                        if (logLevel.value) url += '&level=' + logLevel.value;
                        
                        const res = await fetch(url);
                        if (res.ok) {
                            const data = await res.json();
                            logs.value = data.logs || [];
                        }
                    } catch(e) {}
                };

                let debounceTimer;
                const debounceLoadLogs = () => {
                    clearTimeout(debounceTimer);
                    debounceTimer = setTimeout(loadLogs, 300);
                };

                const loadAuditLogs = async () => {
                    try {
                        const res = await fetch('/api/audit?limit=50');
                        if (res.ok) {
                            const data = await res.json();
                            auditLogs.value = data.logs || [];
                        }
                    } catch(e) {}
                };

                // Insights Functions
                const loadInsights = async () => {
                    if (!projectId.value) return;
                    await loadInsightsSummary();
                };

                const loadInsightsSummary = async () => {
                    try {
                        const res = await fetch('/api/insights/summary?project_id=' + projectId.value);
                        if (res.ok) {
                            insightsSummary.value = await res.json();
                        }
                    } catch(e) { console.error('Failed to load insights summary:', e); }
                };

                const loadSecurityInsights = async () => {
                    try {
                        const res = await fetch('/api/insights/security?project_id=' + projectId.value);
                        if (res.ok) {
                            securityInsights.value = await res.json();
                        }
                    } catch(e) { console.error('Failed to load security insights:', e); }
                };

                const loadDuplicationInsights = async () => {
                    try {
                        const res = await fetch('/api/insights/duplication?project_id=' + projectId.value);
                        if (res.ok) {
                            duplicationInsights.value = await res.json();
                        }
                    } catch(e) { console.error('Failed to load duplication insights:', e); }
                };

                const loadComplexityInsights = async () => {
                    try {
                        const res = await fetch('/api/insights/complexity?project_id=' + projectId.value);
                        if (res.ok) {
                            complexityInsights.value = await res.json();
                        }
                    } catch(e) { console.error('Failed to load complexity insights:', e); }
                };

                // Computed values for insights
                const healthScore = computed(() => {
                    const s = insightsSummary.value;
                    if (!s.total_files) return 100;
                    
                    let score = 100;
                    // Deduct for security issues
                    score -= (s.high_severity || 0) * 10;
                    score -= (s.medium_severity || 0) * 5;
                    score -= (s.low_severity || 0) * 2;
                    // Deduct for secrets
                    score -= (s.secrets_detected || 0) * 15;
                    // Deduct for high complexity
                    score -= Math.min((s.high_complexity_files || 0) * 3, 20);
                    // Deduct for duplication
                    score -= Math.min(Math.floor((s.duplicate_lines || 0) / 100), 15);
                    
                    return Math.max(0, Math.min(100, score));
                });

                const sortedComplexityFiles = computed(() => {
                    if (!complexityInsights.value.files) return [];
                    return [...complexityInsights.value.files].sort((a, b) => b.complexity - a.complexity);
                });

                const maxComplexity = computed(() => {
                    const files = sortedComplexityFiles.value;
                    return files.length > 0 ? files[0].complexity : 1;
                });

                // Charts & Visualizations
                const renderCharts = () => {
                     // Same chart logic as before, just updated ID references if needed
                     const ctx = document.getElementById('langChart');
                     if(ctx && metrics.value.languages) {
                         // Destroy old if exists or reuse? For simplicity, we assume Vue re-mounts clean
                         // Ideally we store chart instance in a ref
                         new Chart(ctx, {
                            type: 'doughnut',
                            data: {
                                labels: Object.keys(metrics.value.languages),
                                datasets: [{
                                    data: Object.values(metrics.value.languages),
                                    backgroundColor: ['#6366f1', '#ec4899', '#10b981', '#f59e0b', '#8b5cf6'],
                                    borderWidth: 0
                                }]
                            },
                            options: { responsive: true, maintainAspectRatio: false, plugins: { legend: { position: 'bottom' } } }
                        });
                     }
                };
                
                const renderDependencyGraph = async () => {
                    // Similar D3 logic as before...
                    // (Omitted for brevity, but essentially fetching /api/graph and using D3)
                    // Copy-paste the logic from previous step, ensuring #dependency-graph exists
                     try {
                        const res = await fetch('/api/graph?project_id=' + projectId.value);
                        if (!res.ok) return;
                        const graphData = await res.json();
                        if (!graphData.nodes || !graphData.nodes.length) {
                             d3.select("#dependency-graph").html('<div style="text-align: center; padding-top: 150px; color: #666;">No dependency data available</div>');
                             return;
                        }
                        const width = document.getElementById('dependency-graph').clientWidth;
                        const height = 400;
                        d3.select("#dependency-graph").html("");
                        const svg = d3.select("#dependency-graph").append("svg").attr("width", width).attr("height", height);
                        const nodes = graphData.nodes.map(d => ({...d}));
                        const links = graphData.links.map(d => ({...d}));
                        const simulation = d3.forceSimulation(nodes)
                            .force("link", d3.forceLink(links).id(d => d.id).distance(100))
                            .force("charge", d3.forceManyBody().strength(-200))
                            .force("center", d3.forceCenter(width / 2, height / 2));
                        const link = svg.append("g").attr("stroke", "#999").attr("stroke-opacity", 0.6).selectAll("line").data(links).join("line").attr("stroke-width", d => Math.sqrt(d.value));
                        const node = svg.append("g").attr("stroke", "#fff").attr("stroke-width", 1.5).selectAll("g").data(nodes).join("g");
                        node.append("circle").attr("r", 5).attr("fill", d => d.type === 'external' ? '#ec4899' : '#6366f1');
                        node.append("title").text(d => d.id);
                        simulation.on("tick", () => {
                            link.attr("x1", d => d.source.x).attr("y1", d => d.source.y).attr("x2", d => d.target.x).attr("y2", d => d.target.y);
                            node.attr("transform", d => "translate(" + d.x + "," + d.y + ")");
                        });
                    } catch (e) {}
                };

                const renderHeatmap = () => {
                    // Logic from previous step...
                    if(!rawFiles.value.length) return;
                    const files = rawFiles.value.filter(f => f.complexity > 0).sort((a,b) => b.complexity - a.complexity).slice(0, 50);
                    const container = document.getElementById('heatmap-container');
                    if(!container) return;
                    container.innerHTML = '';
                    const list = document.createElement('div');
                    list.style.display = 'flex'; list.style.flexDirection = 'column'; list.style.gap = '8px';
                    const maxComplexity = files[0].complexity;
                    files.forEach(file => {
                        const intensity = Math.min(file.complexity / 20, 1);
                        const color = "rgba(239, 68, 68, " + (0.1 + intensity * 0.9) + ")";
                        const item = document.createElement('div');
                        item.style.display = 'flex'; item.style.alignItems = 'center'; item.style.gap = '10px'; item.style.fontSize = '0.9em';
                        item.innerHTML = '<div style="width: 40px; text-align: right; font-weight: bold; color: ' + (intensity > 0.5 ? '#ef4444' : '#666') + '">' + file.complexity + '</div>' + 
                                         '<div style="flex: 1; height: 8px; background: #e2e8f0; border-radius: 4px; overflow: hidden;"><div style="width: ' + (file.complexity / maxComplexity * 100) + '%; height: 100%; background: ' + color + '"></div></div>' + 
                                         '<div style="width: 200px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis;" title="' + file.path + '">' + file.path.split(/[\\\\/]/).pop() + '</div>';
                        list.appendChild(item);
                    });
                    container.appendChild(list);
                };

                // Watchers
                watch(activeFileContent, () => {
                    nextTick(() => {
                        document.querySelectorAll('pre code').forEach((block) => {
                            hljs.highlightElement(block);
                        });
                    });
                });
                
                watch(view, (newVal) => {
                    if(newVal === 'dashboard') {
                        nextTick(() => { renderCharts(); renderDependencyGraph(); renderHeatmap(); });
                    }
                });

                // Init
                onMounted(async () => {
                    // WS setup...
                    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
                    const ws = new WebSocket(protocol + '//' + window.location.host + '/ws');
                    ws.onopen = () => connected.value = true;
                    ws.onclose = () => connected.value = false;
                    
                    // Fetch Projects first
                    await fetchProjects();
                    
                    // URL params override?
                    const params = new URLSearchParams(window.location.search);
                    if (params.get('project')) projectId.value = params.get('project');
                    
                    if (projectId.value) {
                       loadProject();
                    }
                    loadLogs();
                    loadAuditLogs();
                });

                return {
                    view, projectId, projects, loading, connected, metrics, todos, logs, auditLogs,
                    logFilter, logLevel, loadLogs, debounceLoadLogs, loadAuditLogs,
                    loadProject, formatNumber, formatTime,
                    // Code Browser
                    fileTree, openFiles, activeFile, activeFileContent, openFile, closeFile, getFileName,
                    // Search
                    searchQuery, searchResults, isSearching, handleSearch, formatPath,
                    // Insights
                    insightTab, insightsSummary, securityInsights, duplicationInsights, complexityInsights,
                    loadInsights, loadInsightsSummary, loadSecurityInsights, loadDuplicationInsights, loadComplexityInsights,
                    healthScore, sortedComplexityFiles, maxComplexity
                };
            }
        }).mount('#app');

        // Utils
        function buildFileTree(files) {
            const root = { children: [] };
            files.forEach(file => {
                const parts = file.path.split(/[\\\\/]/); // Handle both separators
                let current = root;
                parts.forEach((part, i) => {
                    const isFile = i === parts.length - 1;
                    let node = current.children.find(c => c.name === part);
                    if (!node) {
                        node = { name: part, path: parts.slice(0, i+1).join('/'), children: isFile ? null : [] };
                        current.children.push(node);
                    }
                    current = node;
                });
            });
            return root.children;
        }
    </script>
</body>
</html>`
