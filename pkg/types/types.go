package types

import (
	"time"
)

// Label represents a GitHub label object
type Label struct {
	Name        string `json:"name"`
	Color       string `json:"color,omitempty"`
	Description string `json:"description,omitempty"`
}

// PullRequest represents the essential data of a GitHub PR
type PullRequest struct {
	Number    int       `json:"number"`
	Title     string    `json:"title"`
	Author    string    `json:"author"`
	State     string    `json:"state"`
	Body      string    `json:"body"`     // Added: Required for 'view' command
	HTMLURL   string    `json:"html_url"` // Added: Required for 'list' and 'view'
	Labels    []Label   `json:"labels"`   // Changed: From []string to []Label to fix l.Name error
	Assignees []string  `json:"assignees"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Merged    bool      `json:"merged"`
	Draft     bool      `json:"draft"`
	BaseRef   string    `json:"base_ref"`
	HeadRef   string    `json:"head_ref"`
}

// Filter defines a search criterion
type Filter struct {
	Key      string `json:"key"`      // e.g., "label", "author", "created"
	Operator string `json:"operator"` // "=", ">", "<", ">=", "<=", "!="
	Value    string `json:"value"`
}

// MergeConfig contains merging options
type MergeConfig struct {
	Strategy    string `json:"strategy"` // "merge", "squash", "rebase"
	Message     string `json:"message"`
	CommitTitle string `json:"commit_title"`
}

// LabelConfig defines label changes
type LabelConfig struct {
	Add    []string `json:"add,omitempty"`
	Remove []string `json:"remove,omitempty"`
	Set    []string `json:"set,omitempty"` // Replaces all existing labels
}

// AssignConfig defines assignee and reviewer changes
type AssignConfig struct {
	Assignees  []string `json:"assignees,omitempty"`
	Reviewers  []string `json:"reviewers,omitempty"`
	ClearFirst bool     `json:"clear_first"`
}

// Result represents the outcome of an operation on a specific PR
type Result struct {
	PRNumber int   `json:"pr_number"`
	Success  bool  `json:"success"`
	Error    error `json:"error,omitempty"`
}

// Action records an operation for logging or rollback
type Action struct {
	PRNumber int         `json:"pr_number"`
	Type     string      `json:"type"` // "merge", "label", "assign", "close"
	Data     interface{} `json:"data"` // Stores previous state (e.g., []string for labels)
}

// Config represents the structure of the .gh-bulk-pr.yaml file
type Config struct {
	DefaultRepo     string            `yaml:"default_repo"`
	GitHubToken     string            `yaml:"github_token"`
	DefaultLabels   map[string]string `yaml:"default_labels"`
	MaxWorkers      int               `yaml:"max_workers"`
	DryRunByDefault bool              `yaml:"dry_run_by_default"`
}

// BulkOperation defines a complete batch command
type BulkOperation struct {
	Type    string      `json:"type"`
	Filters []Filter    `json:"filters"`
	Action  interface{} `json:"action"`
	DryRun  bool        `json:"dry_run"`
}
