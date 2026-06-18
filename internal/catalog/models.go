package catalog

import "time"

type Repository struct {
	ProjectID         string           `json:"project_id"`
	Name              string           `json:"name"`
	PathWithNamespace string           `json:"path_with_namespace"`
	Namespace         string           `json:"namespace"`
	SourceURL         string           `json:"source_url"`
	DefaultBranch     string           `json:"default_branch"`
	Team              string           `json:"team"`
	Language          string           `json:"language"`
	Tags              []string         `json:"tags"`
	Canonical         *ReadmeDocument  `json:"canonical,omitempty"`
	Branches          []ReadmeDocument `json:"branches"`
	LatestSyncedAt    time.Time        `json:"latest_synced_at"`
}
type ReadmeDocument struct {
	Branch          string         `json:"branch"`
	BranchSlug      string         `json:"branch_slug"`
	Ref             string         `json:"ref"`
	CommitSHA       string         `json:"commit_sha"`
	PipelineURL     string         `json:"pipeline_url"`
	SourcePath      string         `json:"source_path"`
	Content         string         `json:"content,omitempty"`
	SHA256          string         `json:"sha256"`
	SizeBytes       int            `json:"size_bytes"`
	StorageScope    string         `json:"storage_scope"`
	IsDefaultBranch bool           `json:"is_default_branch"`
	SyncedAt        time.Time      `json:"synced_at"`
	Metadata        map[string]any `json:"metadata,omitempty"`
}
type Diagnostics struct {
	InvalidMetadata int      `json:"invalid_metadata"`
	MissingReadme   int      `json:"missing_readme"`
	Errors          []string `json:"errors"`
}
type SearchDocument struct {
	ProjectID, RepositoryName, Namespace, Branch, BranchSlug, Team, Language, Headings, Body string
	Tags                                                                                     []string
	SyncedAt                                                                                 time.Time
}
type CatalogSnapshot struct {
	CentralCommitSHA string                `json:"central_commit_sha"`
	RefreshedAt      time.Time             `json:"refreshed_at"`
	Repositories     []Repository          `json:"repositories"`
	RepositoryByID   map[string]Repository `json:"-"`
	SearchIndex      []SearchDocument      `json:"-"`
	Diagnostics      Diagnostics           `json:"diagnostics"`
}
