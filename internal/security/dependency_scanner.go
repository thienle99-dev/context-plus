package security

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/context-plus/server/internal/store"
)

type DependencyScanner struct {
	store    *store.Store
	rootPath string
}

func NewDependencyScanner(s *store.Store, rootPath string) *DependencyScanner {
	return &DependencyScanner{
		store:    s,
		rootPath: rootPath,
	}
}

type Dependency struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Type    string `json:"type"`
	Source  string `json:"source"`
}

type Vulnerability struct {
	DependencyName string   `json:"dependency_name"`
	Version        string   `json:"version"`
	CVE            string   `json:"cve"`
	Severity       string   `json:"severity"`
	Description    string   `json:"description"`
	FixedIn        string   `json:"fixed_in"`
	References     []string `json:"references"`
}

type License struct {
	DependencyName string `json:"dependency_name"`
	LicenseType    string `json:"license_type"`
	LicenseFile    string `json:"license_file"`
	Compatibility  string `json:"compatibility"`
	Risk           string `json:"risk"`
}

type LicenseCompliance struct {
	TotalDependencies int       `json:"total_dependencies"`
	LicensedCount     int       `json:"licensed_count"`
	UnlicensedCount   int       `json:"unlicensed_count"`
	HighRisk          int       `json:"high_risk"`
	MediumRisk        int       `json:"medium_risk"`
	LowRisk           int       `json:"low_risk"`
	Licenses          []License `json:"licenses"`
}

var knownVulnerabilities = map[string][]Vulnerability{
	"lodash": {
		{
			CVE:         "CVE-2021-23337",
			Severity:    "high",
			Description: "Command injection in lodash",
			FixedIn:     "4.17.21",
			References:  []string{"https://nvd.nist.gov/vuln/detail/CVE-2021-23337"},
		},
	},
	"axios": {
		{
			CVE:         "CVE-2023-45857",
			Severity:    "medium",
			Description: "SSRF vulnerability in axios",
			FixedIn:     "1.6.0",
			References:  []string{"https://nvd.nist.gov/vuln/detail/CVE-2023-45857"},
		},
	},
}

var licenseRisks = map[string]struct {
	risk          string
	compatibility string
}{
	"MIT":          {risk: "low", compatibility: "permissive"},
	"Apache-2.0":   {risk: "low", compatibility: "permissive"},
	"BSD-3-Clause": {risk: "low", compatibility: "permissive"},
	"BSD-2-Clause": {risk: "low", compatibility: "permissive"},
	"ISC":          {risk: "low", compatibility: "permissive"},
	"GPL-3.0":      {risk: "high", compatibility: "copyleft"},
	"GPL-2.0":      {risk: "high", compatibility: "copyleft"},
	"LGPL-3.0":     {risk: "medium", compatibility: "weak-copyleft"},
	"LGPL-2.1":     {risk: "medium", compatibility: "weak-copyleft"},
	"AGPL-3.0":     {risk: "high", compatibility: "copyleft"},
	"MPL-2.0":      {risk: "medium", compatibility: "weak-copyleft"},
	"UNLICENSED":   {risk: "high", compatibility: "unknown"},
}

func (ds *DependencyScanner) AnalyzeDependencyVulnerabilities(ctx context.Context) ([]Vulnerability, error) {
	dependencies, err := ds.extractDependencies()
	if err != nil {
		return nil, err
	}

	var vulnerabilities []Vulnerability

	for _, dep := range dependencies {
		if vulns, exists := knownVulnerabilities[dep.Name]; exists {
			for _, vuln := range vulns {
				vuln.DependencyName = dep.Name
				vuln.Version = dep.Version

				if ds.isVulnerable(dep.Version, vuln.FixedIn) {
					vulnerabilities = append(vulnerabilities, vuln)
				}
			}
		}
	}

	return vulnerabilities, nil
}

func (ds *DependencyScanner) CheckLicenseCompliance(ctx context.Context) (*LicenseCompliance, error) {
	dependencies, err := ds.extractDependencies()
	if err != nil {
		return nil, err
	}

	var licenses []License
	highRisk, mediumRisk, lowRisk := 0, 0, 0
	licensedCount := 0

	for _, dep := range dependencies {
		license := ds.detectLicense(dep)
		licenses = append(licenses, license)

		if license.LicenseType != "UNKNOWN" {
			licensedCount++
		}

		switch license.Risk {
		case "high":
			highRisk++
		case "medium":
			mediumRisk++
		case "low":
			lowRisk++
		}
	}

	return &LicenseCompliance{
		TotalDependencies: len(dependencies),
		LicensedCount:     licensedCount,
		UnlicensedCount:   len(dependencies) - licensedCount,
		HighRisk:          highRisk,
		MediumRisk:        mediumRisk,
		LowRisk:           lowRisk,
		Licenses:          licenses,
	}, nil
}

func (ds *DependencyScanner) extractDependencies() ([]Dependency, error) {
	var dependencies []Dependency

	goDeps, err := ds.extractGoDependencies()
	if err == nil {
		dependencies = append(dependencies, goDeps...)
	}

	npmDeps, err := ds.extractNpmDependencies()
	if err == nil {
		dependencies = append(dependencies, npmDeps...)
	}

	pythonDeps, err := ds.extractPythonDependencies()
	if err == nil {
		dependencies = append(dependencies, pythonDeps...)
	}

	return dependencies, nil
}

func (ds *DependencyScanner) extractGoDependencies() ([]Dependency, error) {
	goModPath := filepath.Join(ds.rootPath, "go.mod")
	if _, err := os.Stat(goModPath); os.IsNotExist(err) {
		return nil, err
	}

	file, err := os.Open(goModPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var dependencies []Dependency
	scanner := bufio.NewScanner(file)
	inRequire := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if strings.HasPrefix(line, "require") {
			inRequire = true
			continue
		}

		if inRequire && line == ")" {
			inRequire = false
			continue
		}

		if inRequire || strings.HasPrefix(line, "require ") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				name := parts[0]
				version := parts[1]

				if name != "(" && name != ")" && !strings.HasPrefix(name, "//") {
					dependencies = append(dependencies, Dependency{
						Name:    name,
						Version: version,
						Type:    "go",
						Source:  "go.mod",
					})
				}
			}
		}
	}

	return dependencies, nil
}

func (ds *DependencyScanner) extractNpmDependencies() ([]Dependency, error) {
	packagePath := filepath.Join(ds.rootPath, "package.json")
	if _, err := os.Stat(packagePath); os.IsNotExist(err) {
		return nil, err
	}

	data, err := os.ReadFile(packagePath)
	if err != nil {
		return nil, err
	}

	var pkg struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}

	if err := json.Unmarshal(data, &pkg); err != nil {
		return nil, err
	}

	var dependencies []Dependency

	for name, version := range pkg.Dependencies {
		dependencies = append(dependencies, Dependency{
			Name:    name,
			Version: strings.TrimPrefix(version, "^"),
			Type:    "npm",
			Source:  "package.json",
		})
	}

	for name, version := range pkg.DevDependencies {
		dependencies = append(dependencies, Dependency{
			Name:    name,
			Version: strings.TrimPrefix(version, "^"),
			Type:    "npm-dev",
			Source:  "package.json",
		})
	}

	return dependencies, nil
}

func (ds *DependencyScanner) extractPythonDependencies() ([]Dependency, error) {
	reqPath := filepath.Join(ds.rootPath, "requirements.txt")
	if _, err := os.Stat(reqPath); os.IsNotExist(err) {
		return nil, err
	}

	file, err := os.Open(reqPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var dependencies []Dependency
	scanner := bufio.NewScanner(file)

	versionPattern := regexp.MustCompile(`([a-zA-Z0-9\-_]+)==([0-9.]+)`)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		matches := versionPattern.FindStringSubmatch(line)
		if len(matches) >= 3 {
			dependencies = append(dependencies, Dependency{
				Name:    matches[1],
				Version: matches[2],
				Type:    "python",
				Source:  "requirements.txt",
			})
		}
	}

	return dependencies, nil
}

func (ds *DependencyScanner) detectLicense(dep Dependency) License {
	license := License{
		DependencyName: dep.Name,
		LicenseType:    "UNKNOWN",
		Risk:           "unknown",
		Compatibility:  "unknown",
	}

	var searchPaths []string
	switch dep.Type {
	case "go":
		searchPaths = []string{
			filepath.Join(ds.rootPath, "vendor", dep.Name, "LICENSE"),
			filepath.Join(ds.rootPath, "vendor", dep.Name, "LICENSE.txt"),
		}
	case "npm", "npm-dev":
		searchPaths = []string{
			filepath.Join(ds.rootPath, "node_modules", dep.Name, "LICENSE"),
			filepath.Join(ds.rootPath, "node_modules", dep.Name, "LICENSE.md"),
			filepath.Join(ds.rootPath, "node_modules", dep.Name, "package.json"),
		}
	case "python":
		searchPaths = []string{
			filepath.Join(ds.rootPath, "venv", "lib", "python3", "site-packages", dep.Name, "LICENSE"),
		}
	}

	for _, path := range searchPaths {
		if licenseType := ds.detectLicenseFromFile(path); licenseType != "" {
			license.LicenseType = licenseType
			license.LicenseFile = path

			if info, exists := licenseRisks[licenseType]; exists {
				license.Risk = info.risk
				license.Compatibility = info.compatibility
			}
			break
		}
	}

	return license
}

func (ds *DependencyScanner) detectLicenseFromFile(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}

	content := string(data)

	licensePatterns := map[string]*regexp.Regexp{
		"MIT":          regexp.MustCompile(`(?i)MIT License`),
		"Apache-2.0":   regexp.MustCompile(`(?i)Apache License.*Version 2\.0`),
		"GPL-3.0":      regexp.MustCompile(`(?i)GNU GENERAL PUBLIC LICENSE.*Version 3`),
		"GPL-2.0":      regexp.MustCompile(`(?i)GNU GENERAL PUBLIC LICENSE.*Version 2`),
		"BSD-3-Clause": regexp.MustCompile(`(?i)BSD 3-Clause`),
		"BSD-2-Clause": regexp.MustCompile(`(?i)BSD 2-Clause`),
		"ISC":          regexp.MustCompile(`(?i)ISC License`),
	}

	for licenseType, pattern := range licensePatterns {
		if pattern.MatchString(content) {
			return licenseType
		}
	}

	if strings.Contains(path, "package.json") {
		var pkg struct {
			License string `json:"license"`
		}
		if err := json.Unmarshal(data, &pkg); err == nil && pkg.License != "" {
			return pkg.License
		}
	}

	return ""
}

func (ds *DependencyScanner) isVulnerable(currentVersion, fixedVersion string) bool {
	if fixedVersion == "" {
		return true
	}

	current := parseVersion(currentVersion)
	fixed := parseVersion(fixedVersion)

	return compareVersions(current, fixed) < 0
}

func parseVersion(version string) []int {
	version = strings.TrimPrefix(version, "v")
	parts := strings.Split(version, ".")
	result := make([]int, 3)

	for i, part := range parts {
		if i >= 3 {
			break
		}
		fmt.Sscanf(part, "%d", &result[i])
	}

	return result
}

func compareVersions(v1, v2 []int) int {
	for i := 0; i < 3; i++ {
		if v1[i] < v2[i] {
			return -1
		}
		if v1[i] > v2[i] {
			return 1
		}
	}
	return 0
}
