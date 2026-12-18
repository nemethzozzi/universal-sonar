package model

// Confidence indicates how certain a technology or configuration finding is.
type Confidence string

const (
	ConfidenceConfirmed Confidence = "Confirmed"
	ConfidenceHigh      Confidence = "High confidence"
	ConfidencePossible  Confidence = "Possible"
	ConfidenceUnknown   Confidence = "Unknown"
	ConfidenceConflict  Confidence = "Conflict"
)

// Mode controls how Universal Sonar handles auto-detection ambiguities.
type Mode string

const (
	ModeAuto   Mode = "auto"
	ModeGuided Mode = "guided"
	ModeManual Mode = "manual"
)

// Finding represents a single detected technology, package manager, or test tool.
type Finding struct {
	Name       string     `json:"name" yaml:"name"`
	Category   string     `json:"category" yaml:"category"` // language | framework | package_manager | testing
	Confidence Confidence `json:"confidence" yaml:"confidence"`
	Evidence   []string   `json:"evidence,omitempty" yaml:"evidence,omitempty"`
	SubApp     string     `json:"sub_app,omitempty" yaml:"sub_app,omitempty"`
}

// CoverageInfo summarizes an existing coverage report found in the project.
type CoverageInfo struct {
	Detected bool       `json:"detected" yaml:"detected"`
	Format   string     `json:"format,omitempty" yaml:"format,omitempty"` // lcov | cobertura
	Paths    []string   `json:"paths,omitempty" yaml:"paths,omitempty"`
	Status   Confidence `json:"status" yaml:"status"`
}

// SubAppInfo describes a detected application directory inside a multi-stack repo.
type SubAppInfo struct {
	Path       string   `json:"path" yaml:"path"`
	Languages  []string `json:"languages,omitempty" yaml:"languages,omitempty"`
	Frameworks []string `json:"frameworks,omitempty" yaml:"frameworks,omitempty"`
}

// DetectionReport is the unified result of technology and structure detection.
type DetectionReport struct {
	Project         string       `json:"project" yaml:"project"`
	Type            string       `json:"type" yaml:"type"`           // Web Application | Multi-Stack Web Application | Unknown
	Structure       string       `json:"structure" yaml:"structure"` // Standard | Multi-Stack
	Languages       []Finding    `json:"languages" yaml:"languages"`
	Frameworks      []Finding    `json:"frameworks" yaml:"frameworks"`
	PackageManagers []Finding    `json:"package_managers,omitempty" yaml:"package_managers,omitempty"`
	Testing         []Finding    `json:"testing,omitempty" yaml:"testing,omitempty"`
	Coverage        CoverageInfo `json:"coverage" yaml:"coverage"`
	Sources         []string     `json:"sources" yaml:"sources"`
	Tests           []string     `json:"tests,omitempty" yaml:"tests,omitempty"`
	Exclusions      []string     `json:"exclusions" yaml:"exclusions"`
	TestInclusions  []string     `json:"test_inclusions,omitempty" yaml:"test_inclusions,omitempty"`
	PythonVersion   string       `json:"python_version,omitempty" yaml:"python_version,omitempty"`
	SubApps         []SubAppInfo `json:"sub_apps,omitempty" yaml:"sub_apps,omitempty"`
	Warnings        []string     `json:"warnings,omitempty" yaml:"warnings,omitempty"`
	HasConflicts    bool         `json:"has_conflicts" yaml:"has_conflicts"`
}

// ProjectFileConfig represents optional `.universal-sonar.yaml` overrides inside a repo.
type ProjectFileConfig struct {
	Framework       string            `yaml:"framework"`
	Sources         []string          `yaml:"sources"`
	Tests           []string          `yaml:"tests"`
	Exclusions      []string          `yaml:"exclusions"`
	TestInclusions  []string          `yaml:"test_inclusions"`
	PythonVersion   string            `yaml:"python_version"`
	Coverage        *CoverageOverride `yaml:"coverage"`
	Prettier        *bool             `yaml:"prettier"`
	Sonar           *SonarOverride    `yaml:"sonar"`
	ExtraProperties map[string]string `yaml:"extra_properties"`
}

// CoverageOverride allows manual override of coverage report paths.
type CoverageOverride struct {
	LCOVPaths   []string `yaml:"lcov_paths"`
	PythonPaths []string `yaml:"python_paths"`
}

// SonarOverride holds optional project metadata overrides.
type SonarOverride struct {
	ProjectKey  string `yaml:"project_key"`
	ProjectName string `yaml:"project_name"`
}

// ResolvedConfig is the final validated configuration written to /tmp/universal-sonar.
type ResolvedConfig struct {
	ProjectKey          string            `yaml:"project_key"`
	ProjectName         string            `yaml:"project_name"`
	HostURL             string            `json:"-" yaml:"-"`
	Token               string            `json:"-" yaml:"-"`
	Mode                Mode              `yaml:"mode"`
	AutoDetect          bool              `yaml:"auto_detect"`
	FrameworkOverride   string            `yaml:"framework_override,omitempty"`
	Sources             []string          `yaml:"sources"`
	Tests               []string          `yaml:"tests,omitempty"`
	Exclusions          []string          `yaml:"exclusions"`
	TestInclusions      []string          `yaml:"test_inclusions,omitempty"`
	LCOVPaths           []string          `yaml:"lcov_paths,omitempty"`
	PythonCoveragePaths []string          `yaml:"python_coverage_paths,omitempty"`
	PHPCoveragePaths    []string          `yaml:"php_coverage_paths,omitempty"`
	GoCoveragePaths     []string          `yaml:"go_coverage_paths,omitempty"`
	PythonVersion       string            `yaml:"python_version,omitempty"`
	SourceEncoding      string            `yaml:"source_encoding"`
	ExistingProperties  string            `yaml:"existing_properties,omitempty"`
	Prettier            bool              `yaml:"prettier,omitempty"`
	ExtraProperties     map[string]string `yaml:"extra_properties,omitempty"`
}

// IssueItem is a simplified SonarQube issue record for JSON/Markdown export.
type IssueItem struct {
	Severity string `json:"severity"`
	Type     string `json:"type"`
	File     string `json:"file"`
	Line     int    `json:"line,omitempty"`
	Message  string `json:"message"`
	Rule     string `json:"rule"`
	Effort   string `json:"effort,omitempty"`
	Key      string `json:"key"`
}

// AnalysisSummary captures post-scan SonarQube status.
type AnalysisSummary struct {
	ProjectKey   string `json:"project_key"`
	DashboardURL string `json:"dashboard_url"`
	CETaskID     string `json:"ce_task_id,omitempty"`
	TaskStatus   string `json:"task_status,omitempty"`
	QualityGate  string `json:"quality_gate,omitempty"`
	OpenIssues   int    `json:"open_issues"`
}
