package api

const dashboardHTML = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Context Plus Dashboard</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            padding: 20px;
        }
        .container { max-width: 1400px; margin: 0 auto; }
        header {
            background: rgba(255, 255, 255, 0.95);
            backdrop-filter: blur(10px);
            padding: 30px;
            border-radius: 20px;
            box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
            margin-bottom: 30px;
        }
        h1 { color: #667eea; font-size: 2.5em; margin-bottom: 10px; }
        .subtitle { color: #666; font-size: 1.1em; }
        .status-bar { display: flex; gap: 15px; margin-top: 20px; flex-wrap: wrap; }
        .status-item {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 10px 20px;
            border-radius: 10px;
            font-size: 0.9em;
            display: flex;
            align-items: center;
            gap: 8px;
        }
        .status-dot {
            width: 8px;
            height: 8px;
            background: #4ade80;
            border-radius: 50%;
            animation: pulse 2s infinite;
        }
        @keyframes pulse { 0%, 100% { opacity: 1; } 50% { opacity: 0.5; } }
        .grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(350px, 1fr));
            gap: 20px;
            margin-bottom: 20px;
        }
        .card {
            background: rgba(255, 255, 255, 0.95);
            backdrop-filter: blur(10px);
            border-radius: 20px;
            padding: 25px;
            box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
            transition: transform 0.3s ease, box-shadow 0.3s ease;
        }
        .card:hover {
            transform: translateY(-5px);
            box-shadow: 0 12px 48px rgba(0, 0, 0, 0.15);
        }
        .card-header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 20px;
        }
        .card-title { font-size: 1.3em; color: #333; font-weight: 600; }
        .card-icon { font-size: 1.5em; }
        .metric {
            font-size: 3em;
            font-weight: 700;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            background-clip: text;
        }
        .metric-label { color: #666; font-size: 0.9em; margin-top: 5px; }
        .log-container, .list-container {
            max-height: 400px;
            overflow-y: auto;
            background: #f8f9fa;
            border-radius: 10px;
            padding: 15px;
        }
        .log-entry {
            padding: 10px;
            margin-bottom: 8px;
            border-radius: 8px;
            font-family: 'Courier New', monospace;
            font-size: 0.85em;
            border-left: 3px solid #667eea;
            background: white;
        }
        .log-entry.INFO { border-left-color: #3b82f6; }
        .log-entry.WARN { border-left-color: #f59e0b; }
        .log-entry.ERROR { border-left-color: #ef4444; }
        .log-time { color: #666; font-size: 0.9em; }
        .log-level {
            display: inline-block;
            padding: 2px 8px;
            border-radius: 4px;
            font-weight: 600;
            font-size: 0.85em;
            margin: 0 8px;
        }
        .log-level.INFO { background: #dbeafe; color: #1e40af; }
        .log-level.WARN { background: #fef3c7; color: #92400e; }
        .log-level.ERROR { background: #fee2e2; color: #991b1b; }
        .language-bar { display: flex; gap: 10px; flex-wrap: wrap; margin-top: 15px; }
        .language-tag, .tool-item, .project-item {
            padding: 8px 15px;
            border-radius: 20px;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            font-size: 0.85em;
            font-weight: 500;
        }
        .tool-item, .project-item {
            background: white;
            color: #667eea;
            border: 2px solid #667eea;
            margin-bottom: 8px;
            display: flex;
            justify-content: space-between;
            align-items: center;
            cursor: pointer;
            transition: all 0.2s ease;
        }
        .tool-item:hover, .project-item:hover {
            background: #667eea;
            color: white;
        }
        .tool-desc {
            font-size: 0.8em;
            opacity: 0.8;
        }
        .refresh-btn {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            border: none;
            padding: 10px 20px;
            border-radius: 10px;
            cursor: pointer;
            font-size: 0.9em;
            font-weight: 600;
            transition: transform 0.2s ease;
        }
        .refresh-btn:hover { transform: scale(1.05); }
        .refresh-btn:active { transform: scale(0.95); }
        .input-group { display: flex; gap: 10px; margin-bottom: 20px; }
        input {
            flex: 1;
            padding: 12px;
            border: 2px solid #e5e7eb;
            border-radius: 10px;
            font-size: 0.9em;
            transition: border-color 0.3s ease;
        }
        input:focus { outline: none; border-color: #667eea; }
        .error-message {
            background: #fee2e2;
            color: #991b1b;
            padding: 15px;
            border-radius: 10px;
            margin-bottom: 20px;
        }
    </style>
</head>
<body>
    <div class="container">
        <header>
            <h1>🚀 Context Plus Dashboard</h1>
            <p class="subtitle">Real-time monitoring and data visualization</p>
            <div class="status-bar">
                <div class="status-item">
                    <span class="status-dot"></span>
                    <span id="api-status">API Connected</span>
                </div>
                <div class="status-item">
                    <span>Version: <strong>0.1.0</strong></span>
                </div>
            </div>
        </header>
        <div class="input-group">
            <input type="text" id="project-id" placeholder="Enter Project ID (e.g., myapp)" value="">
            <button class="refresh-btn" onclick="loadAllData()">🔄 Refresh Data</button>
        </div>
        <div id="error-container"></div>
        <div class="grid">
            <div class="card">
                <div class="card-header">
                    <span class="card-title">📁 Total Files</span>
                    <span class="card-icon">📊</span>
                </div>
                <div class="metric" id="total-files">-</div>
                <div class="metric-label">Indexed files</div>
            </div>
            <div class="card">
                <div class="card-header">
                    <span class="card-title">📝 Lines of Code</span>
                    <span class="card-icon">💻</span>
                </div>
                <div class="metric" id="total-loc">-</div>
                <div class="metric-label">Total LOC</div>
            </div>
            <div class="card">
                <div class="card-header">
                    <span class="card-title">🎯 Complexity</span>
                    <span class="card-icon">📈</span>
                </div>
                <div class="metric" id="avg-complexity">-</div>
                <div class="metric-label">Average complexity</div>
            </div>
        </div>
        <div class="grid">
            <div class="card">
                <div class="card-header">
                    <span class="card-title">🔧 Available Tools</span>
                    <button class="refresh-btn" onclick="loadTools()">Refresh</button>
                </div>
                <div class="list-container" id="tools"></div>
            </div>
            <div class="card">
                <div class="card-header">
                    <span class="card-title">📦 Projects</span>
                    <button class="refresh-btn" onclick="loadProjects()">Refresh</button>
                </div>
                <div class="list-container" id="projects"></div>
            </div>
        </div>
        <div class="grid">
            <div class="card">
                <div class="card-header">
                    <span class="card-title">🌐 Languages</span>
                    <button class="refresh-btn" onclick="loadMetrics()">Refresh</button>
                </div>
                <div class="language-bar" id="languages"></div>
            </div>
            <div class="card">
                <div class="card-header">
                    <span class="card-title">📋 Recent Logs</span>
                    <button class="refresh-btn" onclick="loadLogs()">Refresh</button>
                </div>
                <div class="log-container" id="logs"></div>
            </div>
        </div>
    </div>
    <script>
        const API_BASE = window.location.origin;
        async function checkHealth() {
            try {
                const response = await fetch(API_BASE + '/health');
                const data = await response.json();
                document.getElementById('api-status').textContent = 'API Connected ✓';
                return true;
            } catch (error) {
                document.getElementById('api-status').textContent = 'API Disconnected ✗';
                showError('Cannot connect to API server');
                return false;
            }
        }
        async function loadTools() {
            try {
                const response = await fetch(API_BASE + '/api/tools');
                if (!response.ok) throw new Error('Failed to load tools');
                const data = await response.json();
                const toolsDiv = document.getElementById('tools');
                toolsDiv.innerHTML = '';
                if (data.tools && data.tools.length > 0) {
                    data.tools.forEach(tool => {
                        const item = document.createElement('div');
                        item.className = 'tool-item';
                        item.innerHTML = '<div><strong>' + tool.name + '</strong><div class="tool-desc">' + tool.description + '</div></div>';
                        toolsDiv.appendChild(item);
                    });
                } else {
                    toolsDiv.innerHTML = '<div style="text-align: center; color: #666;">No tools available</div>';
                }
            } catch (error) {
                console.error('Failed to load tools:', error);
            }
        }
        async function loadProjects() {
            try {
                const response = await fetch(API_BASE + '/api/projects');
                if (!response.ok) throw new Error('Failed to load projects');
                const data = await response.json();
                const projectsDiv = document.getElementById('projects');
                projectsDiv.innerHTML = '';
                if (data.projects && data.projects.length > 0) {
                    data.projects.forEach(project => {
                        const item = document.createElement('div');
                        item.className = 'project-item';
                        item.textContent = project;
                        item.onclick = () => {
                            document.getElementById('project-id').value = project;
                            loadAllData();
                        };
                        projectsDiv.appendChild(item);
                    });
                } else {
                    projectsDiv.innerHTML = '<div style="text-align: center; color: #666;">No projects indexed</div>';
                }
            } catch (error) {
                console.error('Failed to load projects:', error);
            }
        }
        async function loadMetrics() {
            const projectId = document.getElementById('project-id').value.trim();
            if (!projectId) { showError('Please enter a Project ID'); return; }
            clearError();
            try {
                const response = await fetch(API_BASE + '/api/metrics?project_id=' + projectId);
                if (!response.ok) throw new Error('HTTP ' + response.status);
                const data = await response.json();
                document.getElementById('total-files').textContent = data.total_files || 0;
                document.getElementById('total-loc').textContent = (data.total_loc || 0).toLocaleString();
                document.getElementById('avg-complexity').textContent = (data.average_complexity || 0).toFixed(1);
                const languagesDiv = document.getElementById('languages');
                languagesDiv.innerHTML = '';
                if (data.languages) {
                    Object.entries(data.languages).forEach(([lang, count]) => {
                        const tag = document.createElement('div');
                        tag.className = 'language-tag';
                        tag.textContent = lang + ': ' + count;
                        languagesDiv.appendChild(tag);
                    });
                }
            } catch (error) {
                showError('Failed to load metrics: ' + error.message);
            }
        }
        async function loadLogs() {
            try {
                const response = await fetch(API_BASE + '/api/logs?limit=20');
                if (!response.ok) throw new Error('Failed to load logs');
                const data = await response.json();
                const logsDiv = document.getElementById('logs');
                logsDiv.innerHTML = '';
                if (data.logs && data.logs.length > 0) {
                    data.logs.reverse().forEach(log => {
                        const entry = document.createElement('div');
                        entry.className = 'log-entry ' + log.level;
                        const time = new Date(log.timestamp).toLocaleTimeString();
                        entry.innerHTML = '<span class="log-time">' + time + '</span>' +
                            '<span class="log-level ' + log.level + '">' + log.level + '</span>' +
                            '<span>' + log.message + '</span>';
                        logsDiv.appendChild(entry);
                    });
                } else {
                    logsDiv.innerHTML = '<div style="text-align: center; color: #666;">No logs available</div>';
                }
            } catch (error) {
                console.error('Failed to load logs:', error);
            }
        }
        function loadAllData() { loadMetrics(); loadLogs(); }
        function showError(message) {
            document.getElementById('error-container').innerHTML = '<div class="error-message">⚠️ ' + message + '</div>';
        }
        function clearError() { document.getElementById('error-container').innerHTML = ''; }
        setInterval(loadLogs, 5000);
        checkHealth();
        loadLogs();
        loadTools();
        loadProjects();
        const urlParams = new URLSearchParams(window.location.search);
        const projectId = urlParams.get('project');
        if (projectId) {
            document.getElementById('project-id').value = projectId;
            loadAllData();
        }
    </script>
</body>
</html>`
