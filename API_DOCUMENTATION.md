# HTTP API Documentation

Context Plus includes an HTTP API server for viewing indexed data and application logs. This runs alongside the MCP server for debugging and monitoring.

## Starting the Server

The HTTP API server starts automatically with the MCP server:

```bash
# Default port 8080
./context-plus

# Custom port
./context-plus --api-port 9000
```

## Base URL

```
http://localhost:8080
```

---

## Endpoints

### Health Check

**GET** `/health`

Check if the server is running.

**Response:**

```json
{
  "status": "ok",
  "time": "2025-12-08T17:40:00Z"
}
```

---

### System Stats

**GET** `/api/stats`

Get overall system statistics.

**Response:**

```json
{
  "uptime": "2h30m",
  "version": "0.1.0",
  "status": "running"
}
```

---

### List Files

**GET** `/api/files?project_id={id}`

Get all indexed files for a project.

**Parameters:**

- `project_id` (required): Project identifier

**Response:**

```json
{
  "project_id": "myapp",
  "count": 42,
  "files": [
    {
      "path": "internal/store/store.go",
      "hash": "abc123...",
      "size": 4180,
      "mod_time": 1702000000,
      "language": "go",
      "loc": 178,
      "complexity": 15
    }
  ]
}
```

---

### Get Symbols

**GET** `/api/symbols?project_id={id}&file_path={path}`

Get symbols defined in a specific file.

**Parameters:**

- `project_id` (required): Project identifier
- `file_path` (required): File path

**Response:**

```json
{
  "project_id": "myapp",
  "file_path": "internal/store/store.go",
  "count": 12,
  "symbols": [
    {
      "id": 1,
      "file_path": "internal/store/store.go",
      "name": "Store",
      "kind": "struct",
      "start_line": 12,
      "end_line": 14,
      "signature": "type Store",
      "doc": "Store manages database operations"
    }
  ]
}
```

---

### Get Metrics

**GET** `/api/metrics?project_id={id}`

Get code metrics for a project.

**Parameters:**

- `project_id` (required): Project identifier

**Response:**

```json
{
  "project_id": "myapp",
  "total_files": 42,
  "total_loc": 5234,
  "total_complexity": 187,
  "average_complexity": 4.45,
  "languages": {
    "go": 38,
    "md": 4
  }
}
```

---

### Get Logs

**GET** `/api/logs?limit={n}`

Get recent application logs.

**Parameters:**

- `limit` (optional): Number of logs to return (default: 100)

**Response:**

```json
{
  "count": 50,
  "logs": [
    {
      "timestamp": "2025-12-08T17:40:00Z",
      "level": "INFO",
      "message": "Starting Context Plus",
      "context": {
        "version": "0.1.0",
        "api_port": 8080
      }
    },
    {
      "timestamp": "2025-12-08T17:40:01Z",
      "level": "INFO",
      "message": "Starting HTTP API server",
      "context": {
        "port": 8080
      }
    }
  ]
}
```

---

### Get Project Details

**GET** `/api/projects/{project_id}`

Get details about a specific project.

**Response:**

```json
{
  "id": "myapp",
  "path": "/home/user/projects/myapp"
}
```

---

## Log Levels

Logs are categorized by severity:

- `DEBUG`: Detailed debugging information
- `INFO`: General informational messages
- `WARN`: Warning messages
- `ERROR`: Error messages

---

## CORS

The API server has CORS enabled for all origins, allowing browser-based tools to access the API.

---

## Example Usage

### Using curl

```bash
# Check health
curl http://localhost:8080/health

# Get files for a project
curl "http://localhost:8080/api/files?project_id=myapp"

# Get symbols
curl "http://localhost:8080/api/symbols?project_id=myapp&file_path=internal/store/store.go"

# Get metrics
curl "http://localhost:8080/api/metrics?project_id=myapp"

# Get recent logs
curl "http://localhost:8080/api/logs?limit=50"
```

### Using JavaScript (Browser)

```javascript
// Get files
fetch("http://localhost:8080/api/files?project_id=myapp")
  .then((res) => res.json())
  .then((data) => console.log(data));

// Get logs
fetch("http://localhost:8080/api/logs?limit=100")
  .then((res) => res.json())
  .then((data) => console.log(data.logs));
```

---

## Log Files

In addition to the HTTP API, logs are also written to disk:

**Location:** `~/.context-plus/logs/`

**Format:** `context-plus-YYYY-MM-DD.log`

**Example:**

```
[2025-12-08T17:40:00+07:00] INFO: Starting Context Plus
  Context: map[api_port:8080 version:0.1.0]
[2025-12-08T17:40:01+07:00] INFO: Starting HTTP API server
  Context: map[port:8080]
```

---

## Use Cases

### 1. Monitoring

Check application health and view real-time logs:

```bash
watch -n 5 'curl -s http://localhost:8080/api/logs?limit=10'
```

### 2. Debugging

View indexed data to verify indexing is working:

```bash
curl "http://localhost:8080/api/files?project_id=myapp" | jq '.count'
```

### 3. Metrics Dashboard

Build a simple dashboard to visualize project metrics:

```html
<script>
  fetch("http://localhost:8080/api/metrics?project_id=myapp")
    .then((res) => res.json())
    .then((data) => {
      document.getElementById("loc").textContent = data.total_loc;
      document.getElementById("files").textContent = data.total_files;
    });
</script>
```

---

## Security Note

⚠️ **Warning**: This API server is intended for local development and debugging only. It does not include authentication or authorization. Do not expose it to the internet.

For production use, consider:

- Adding authentication (API keys, JWT)
- Rate limiting
- HTTPS/TLS
- Firewall rules
