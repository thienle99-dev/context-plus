package analysis

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/context-plus/server/internal/store"
)

// ParseGoCoverage parses a Go coverage profile content and returns a map of FileCoverage.
// moduleName is used to strip the module prefix from file paths to make them relative.
func ParseGoCoverage(content string, moduleName string) (map[string]*store.FileCoverage, error) {
	scanner := bufio.NewScanner(strings.NewReader(content))

	type covData struct {
		TotalStmts      int
		CoveredStmts    int
		UncoveredBlocks []string
	}

	coverageMap := make(map[string]*covData)

	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "mode:") {
			continue
		}

		parts := strings.Fields(line)
		// Expected: path:start.col,end.col numStmt count
		if len(parts) != 3 {
			continue
		}

		locParts := strings.Split(parts[0], ":")
		if len(locParts) != 2 {
			continue
		}

		fullPath := locParts[0]
		rangeStr := locParts[1]
		rangeParts := strings.Split(rangeStr, ",")
		if len(rangeParts) != 2 {
			continue
		}

		starLineStr := strings.Split(rangeParts[0], ".")[0]
		endLineStr := strings.Split(rangeParts[1], ".")[0]

		numStmt, err1 := strconv.Atoi(parts[1])
		count, err2 := strconv.Atoi(parts[2])

		if err1 != nil || err2 != nil {
			continue
		}

		relPath := fullPath
		if moduleName != "" && strings.HasPrefix(fullPath, moduleName) {
			relPath = strings.TrimPrefix(fullPath, moduleName)
			relPath = strings.TrimPrefix(relPath, "/")
		}

		if _, ok := coverageMap[relPath]; !ok {
			coverageMap[relPath] = &covData{}
		}

		entry := coverageMap[relPath]
		entry.TotalStmts += numStmt
		if count > 0 {
			entry.CoveredStmts += numStmt
		} else {
			entry.UncoveredBlocks = append(entry.UncoveredBlocks, fmt.Sprintf("%s-%s", starLineStr, endLineStr))
		}
	}

	result := make(map[string]*store.FileCoverage)
	now := time.Now().Unix()

	for path, data := range coverageMap {
		percent := 0.0
		if data.TotalStmts > 0 {
			percent = float64(data.CoveredStmts) / float64(data.TotalStmts) * 100
		}

		result[path] = &store.FileCoverage{
			FilePath:        path,
			Percent:         percent,
			UncoveredRanges: strings.Join(data.UncoveredBlocks, ","),
			UpdatedAt:       now,
		}
	}

	return result, nil
}
