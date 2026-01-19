package git

import (
	"bufio"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type GitClient struct {
	repoPath string
}

func NewGitClient(repoPath string) *GitClient {
	return &GitClient{repoPath: repoPath}
}

type CommitInfo struct {
	Hash         string    `json:"hash"`
	Author       string    `json:"author"`
	Email        string    `json:"email"`
	Date         time.Time `json:"date"`
	Message      string    `json:"message"`
	FilesChanged int       `json:"files_changed"`
	Insertions   int       `json:"insertions"`
	Deletions    int       `json:"deletions"`
}

type FileHistory struct {
	FilePath     string       `json:"file_path"`
	Commits      []CommitInfo `json:"commits"`
	TotalCommits int          `json:"total_commits"`
}

type BlameInfo struct {
	FilePath string      `json:"file_path"`
	Lines    []BlameLine `json:"lines"`
}

type BlameLine struct {
	LineNumber int       `json:"line_number"`
	Hash       string    `json:"hash"`
	Author     string    `json:"author"`
	Date       time.Time `json:"date"`
	Content    string    `json:"content"`
}

type HotSpot struct {
	FilePath     string    `json:"file_path"`
	ChangeCount  int       `json:"change_count"`
	AuthorCount  int       `json:"author_count"`
	LastModified time.Time `json:"last_modified"`
	ChurnScore   float64   `json:"churn_score"`
}

type CodeOwnership struct {
	FilePath     string         `json:"file_path"`
	Owners       map[string]int `json:"owners"`
	PrimaryOwner string         `json:"primary_owner"`
	TotalLines   int            `json:"total_lines"`
}

type CommitImpact struct {
	Hash          string   `json:"hash"`
	FilesAffected []string `json:"files_affected"`
	TotalChanges  int      `json:"total_changes"`
	Insertions    int      `json:"insertions"`
	Deletions     int      `json:"deletions"`
}

func (g *GitClient) IsGitRepo() bool {
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	cmd.Dir = g.repoPath
	err := cmd.Run()
	return err == nil
}

func (g *GitClient) GetFileHistory(filePath string, limit int) (*FileHistory, error) {
	if limit == 0 {
		limit = 50
	}

	cmd := exec.Command("git", "log",
		"--follow",
		"--pretty=format:%H|%an|%ae|%at|%s",
		"--numstat",
		fmt.Sprintf("-%d", limit),
		"--", filePath)
	cmd.Dir = g.repoPath

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git log failed: %w", err)
	}

	commits := parseGitLog(string(output))

	return &FileHistory{
		FilePath:     filePath,
		Commits:      commits,
		TotalCommits: len(commits),
	}, nil
}

func (g *GitClient) GetBlame(filePath string) (*BlameInfo, error) {
	cmd := exec.Command("git", "blame", "--line-porcelain", filePath)
	cmd.Dir = g.repoPath

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git blame failed: %w", err)
	}

	lines := parseGitBlame(string(output))

	return &BlameInfo{
		FilePath: filePath,
		Lines:    lines,
	}, nil
}

func (g *GitClient) AnalyzeHotSpots(sinceDate time.Time) ([]HotSpot, error) {
	cmd := exec.Command("git", "log",
		"--all",
		"--format=%H",
		"--name-only",
		fmt.Sprintf("--since=%s", sinceDate.Format("2006-01-02")))
	cmd.Dir = g.repoPath

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git log failed: %w", err)
	}

	fileChanges := make(map[string]int)
	fileAuthors := make(map[string]map[string]bool)
	fileLastModified := make(map[string]time.Time)

	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	var currentCommit string

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		if len(line) == 40 {
			currentCommit = line
		} else {
			fileChanges[line]++

			if fileAuthors[line] == nil {
				fileAuthors[line] = make(map[string]bool)
			}

			author, err := g.getCommitAuthor(currentCommit)
			if err == nil {
				fileAuthors[line][author] = true
			}

			modTime, err := g.getCommitDate(currentCommit)
			if err == nil {
				if fileLastModified[line].IsZero() || modTime.After(fileLastModified[line]) {
					fileLastModified[line] = modTime
				}
			}
		}
	}

	var hotspots []HotSpot
	for file, changes := range fileChanges {
		if changes < 2 {
			continue
		}

		authorCount := len(fileAuthors[file])
		churnScore := float64(changes) * (1.0 + float64(authorCount)*0.1)

		hotspots = append(hotspots, HotSpot{
			FilePath:     file,
			ChangeCount:  changes,
			AuthorCount:  authorCount,
			LastModified: fileLastModified[file],
			ChurnScore:   churnScore,
		})
	}

	return hotspots, nil
}

func (g *GitClient) GetCommitImpact(commitHash string) (*CommitImpact, error) {
	cmd := exec.Command("git", "show", "--stat", "--format=%H", commitHash)
	cmd.Dir = g.repoPath

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git show failed: %w", err)
	}

	lines := strings.Split(string(output), "\n")
	var filesAffected []string
	totalInsertions := 0
	totalDeletions := 0

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, commitHash) {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) >= 3 && strings.Contains(line, "|") {
			fileName := parts[0]
			filesAffected = append(filesAffected, fileName)

			for i, part := range parts {
				if part == "+" || part == "-" {
					continue
				}
				if strings.HasSuffix(part, "+") {
					if num, err := strconv.Atoi(strings.TrimSuffix(part, "+")); err == nil {
						totalInsertions += num
					}
				}
				if i > 0 && parts[i-1] == "+" {
					if num, err := strconv.Atoi(part); err == nil {
						totalInsertions += num
					}
				}
				if strings.HasSuffix(part, "-") {
					if num, err := strconv.Atoi(strings.TrimSuffix(part, "-")); err == nil {
						totalDeletions += num
					}
				}
			}
		}
	}

	return &CommitImpact{
		Hash:          commitHash,
		FilesAffected: filesAffected,
		TotalChanges:  totalInsertions + totalDeletions,
		Insertions:    totalInsertions,
		Deletions:     totalDeletions,
	}, nil
}

func (g *GitClient) GetCommitsSince(hash string, limit int) ([]CommitInfo, error) {
	args := []string{"log", "--pretty=format:%H|%an|%ae|%at|%s", "--numstat"}
	if hash != "" {
		args = append(args, hash+"..HEAD")
	}
	if limit > 0 {
		args = append(args, fmt.Sprintf("-%d", limit))
	}

	cmd := exec.Command("git", args...)
	cmd.Dir = g.repoPath

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git log failed: %w", err)
	}

	return parseGitLog(string(output)), nil
}

func (g *GitClient) GetCommitDiff(hash string) (string, error) {
	cmd := exec.Command("git", "show", "--pretty=format:", hash)
	cmd.Dir = g.repoPath

	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git show diff failed: %w", err)
	}

	return string(output), nil
}

func (g *GitClient) TrackCodeOwnership(filePath string) (*CodeOwnership, error) {
	blame, err := g.GetBlame(filePath)
	if err != nil {
		return nil, err
	}

	owners := make(map[string]int)
	for _, line := range blame.Lines {
		owners[line.Author]++
	}

	primaryOwner := ""
	maxLines := 0
	for author, lines := range owners {
		if lines > maxLines {
			maxLines = lines
			primaryOwner = author
		}
	}

	return &CodeOwnership{
		FilePath:     filePath,
		Owners:       owners,
		PrimaryOwner: primaryOwner,
		TotalLines:   len(blame.Lines),
	}, nil
}

func (g *GitClient) getCommitAuthor(hash string) (string, error) {
	cmd := exec.Command("git", "show", "-s", "--format=%an", hash)
	cmd.Dir = g.repoPath
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

func (g *GitClient) getCommitDate(hash string) (time.Time, error) {
	cmd := exec.Command("git", "show", "-s", "--format=%at", hash)
	cmd.Dir = g.repoPath
	output, err := cmd.Output()
	if err != nil {
		return time.Time{}, err
	}

	timestamp, err := strconv.ParseInt(strings.TrimSpace(string(output)), 10, 64)
	if err != nil {
		return time.Time{}, err
	}

	return time.Unix(timestamp, 0), nil
}

func parseGitLog(output string) []CommitInfo {
	var commits []CommitInfo
	lines := strings.Split(output, "\n")

	var currentCommit *CommitInfo

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if strings.Contains(line, "|") && !strings.Contains(line, "\t") {
			parts := strings.Split(line, "|")
			if len(parts) >= 5 {
				timestamp, _ := strconv.ParseInt(parts[3], 10, 64)

				currentCommit = &CommitInfo{
					Hash:    parts[0],
					Author:  parts[1],
					Email:   parts[2],
					Date:    time.Unix(timestamp, 0),
					Message: parts[4],
				}
				commits = append(commits, *currentCommit)
			}
		} else if strings.Contains(line, "\t") && currentCommit != nil {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				insertions, _ := strconv.Atoi(parts[0])
				deletions, _ := strconv.Atoi(parts[1])

				if len(commits) > 0 {
					commits[len(commits)-1].Insertions += insertions
					commits[len(commits)-1].Deletions += deletions
					commits[len(commits)-1].FilesChanged++
				}
			}
		}
	}

	return commits
}

func parseGitBlame(output string) []BlameLine {
	var lines []BlameLine
	scanner := bufio.NewScanner(strings.NewReader(output))

	var currentHash, currentAuthor string
	var currentDate time.Time
	lineNumber := 0

	for scanner.Scan() {
		line := scanner.Text()

		if len(line) > 0 && line[0] != '\t' {
			parts := strings.Fields(line)
			if len(parts) > 0 && len(parts[0]) == 40 {
				currentHash = parts[0]
				if len(parts) > 2 {
					lineNumber, _ = strconv.Atoi(parts[2])
				}
			} else if strings.HasPrefix(line, "author ") {
				currentAuthor = strings.TrimPrefix(line, "author ")
			} else if strings.HasPrefix(line, "author-time ") {
				timeStr := strings.TrimPrefix(line, "author-time ")
				timestamp, _ := strconv.ParseInt(timeStr, 10, 64)
				currentDate = time.Unix(timestamp, 0)
			}
		} else if len(line) > 0 && line[0] == '\t' {
			content := strings.TrimPrefix(line, "\t")

			lines = append(lines, BlameLine{
				LineNumber: lineNumber,
				Hash:       currentHash,
				Author:     currentAuthor,
				Date:       currentDate,
				Content:    content,
			})
		}
	}

	return lines
}
