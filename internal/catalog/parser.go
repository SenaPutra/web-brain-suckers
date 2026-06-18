package catalog

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"
	"time"
)

type meta struct {
	ProjectID, Name, PathWithNamespace, Namespace, SourceURL, DefaultBranch, SourceBranch, SourceRef, SourceCommitSHA, SourcePipelineURL, ReadmeSourcePath, ReadmeSHA256, Team, Language, StorageScope string
	ReadmeSizeBytes                                                                                                                                                                                    int
	Tags                                                                                                                                                                                               []string
	IsDefaultBranch                                                                                                                                                                                    bool
	SyncedAt                                                                                                                                                                                           string
}
type entry struct {
	m         meta
	mm        map[string]any
	readme    string
	slug      string
	canonical bool
	base      string
}

func ParseArchive(r io.Reader, maxReadme int64, sha string) (CatalogSnapshot, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return CatalogSnapshot{}, err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	files := map[string][]byte{}
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			return CatalogSnapshot{}, e
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		n := stripRoot(h.Name)
		if !strings.HasPrefix(n, "repositories/") {
			continue
		}
		if strings.HasSuffix(n, "metadata.json") || strings.HasSuffix(strings.ToLower(n), "readme.md") {
			lim := int64(8 << 20)
			if strings.HasSuffix(strings.ToLower(n), "readme.md") {
				lim = maxReadme
			}
			b, _ := io.ReadAll(io.LimitReader(tr, lim+1))
			files[n] = b
		}
	}
	byRepo := map[string]*Repository{}
	diag := Diagnostics{}
	for p, b := range files {
		if !strings.HasSuffix(p, "metadata.json") {
			continue
		}
		var m meta
		var mm map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			diag.InvalidMetadata++
			diag.Errors = append(diag.Errors, fmt.Sprintf("%s: invalid metadata: %v", p, err))
			continue
		}
		_ = json.Unmarshal(b, &mm)
		base := path.Dir(p)
		rb := base + "/README.md"
		read, ok := files[rb]
		if !ok {
			diag.MissingReadme++
			diag.Errors = append(diag.Errors, fmt.Sprintf("%s: missing README.md", base))
			continue
		}
		if m.ProjectID == "" {
			m.ProjectID = segment(base, 1)
		}
		if m.Name == "" {
			m.Name = path.Base(m.PathWithNamespace)
		}
		repo := byRepo[m.ProjectID]
		if repo == nil {
			repo = &Repository{ProjectID: m.ProjectID, Name: m.Name, PathWithNamespace: m.PathWithNamespace, Namespace: m.Namespace, SourceURL: m.SourceURL, DefaultBranch: m.DefaultBranch, Team: m.Team, Language: m.Language, Tags: normTags(m.Tags)}
			byRepo[m.ProjectID] = repo
		}
		doc := docFrom(m, mm, string(read))
		if strings.Contains(base, "/branches/") {
			doc.BranchSlug = path.Base(base)
			repo.Branches = append(repo.Branches, doc)
		} else {
			repo.Canonical = &doc
		}
		if doc.SyncedAt.After(repo.LatestSyncedAt) {
			repo.LatestSyncedAt = doc.SyncedAt
		}
	}
	repos := make([]Repository, 0, len(byRepo))
	idx := []SearchDocument{}
	byID := map[string]Repository{}
	for _, rp := range byRepo {
		sort.Slice(rp.Branches, func(i, j int) bool { return rp.Branches[i].Branch < rp.Branches[j].Branch })
		repos = append(repos, *rp)
	}
	sort.Slice(repos, func(i, j int) bool { return strings.ToLower(repos[i].Name) < strings.ToLower(repos[j].Name) })
	for _, r := range repos {
		byID[r.ProjectID] = r
		add := func(d ReadmeDocument) {
			heads := headings(d.Content)
			idx = append(idx, SearchDocument{ProjectID: r.ProjectID, RepositoryName: r.Name, Namespace: r.Namespace, Branch: d.Branch, BranchSlug: d.BranchSlug, Team: r.Team, Language: r.Language, Tags: r.Tags, Headings: heads, Body: d.Content, SyncedAt: d.SyncedAt})
		}
		if r.Canonical != nil {
			add(*r.Canonical)
		}
		for _, b := range r.Branches {
			add(b)
		}
	}
	return CatalogSnapshot{CentralCommitSHA: sha, RefreshedAt: time.Now().UTC(), Repositories: repos, RepositoryByID: byID, SearchIndex: idx, Diagnostics: diag}, nil
}
func stripRoot(n string) string {
	n = strings.TrimPrefix(n, "./")
	if i := strings.Index(n, "repositories/"); i >= 0 {
		return n[i:]
	}
	return n
}
func segment(p string, i int) string {
	s := strings.Split(p, "/")
	if len(s) > i {
		return s[i]
	}
	return ""
}
func docFrom(m meta, mm map[string]any, c string) ReadmeDocument {
	t, _ := time.Parse(time.RFC3339, m.SyncedAt)
	br := m.SourceBranch
	if br == "" {
		br = m.SourceRef
	}
	return ReadmeDocument{Branch: br, Ref: m.SourceRef, CommitSHA: m.SourceCommitSHA, PipelineURL: m.SourcePipelineURL, SourcePath: m.ReadmeSourcePath, Content: c, SHA256: m.ReadmeSHA256, SizeBytes: m.ReadmeSizeBytes, StorageScope: m.StorageScope, IsDefaultBranch: m.IsDefaultBranch, SyncedAt: t, Metadata: mm}
}
func normTags(in []string) []string {
	m := map[string]bool{}
	for _, t := range in {
		t = strings.ToLower(strings.TrimSpace(t))
		if t != "" {
			m[t] = true
		}
	}
	out := []string{}
	for t := range m {
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}
func headings(s string) string {
	var b strings.Builder
	for _, l := range strings.Split(s, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "#") {
			b.WriteString(l)
			b.WriteByte('\n')
		}
	}
	return b.String()
}
