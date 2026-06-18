package search

import (
	"brain-sucker-web/internal/catalog"
	"sort"
	"strings"
)

type Result struct {
	ProjectID      string `json:"project_id"`
	RepositoryName string `json:"repository_name"`
	Namespace      string `json:"namespace"`
	Branch         string `json:"branch"`
	BranchSlug     string `json:"branch_slug"`
	Snippet        string `json:"snippet"`
	Score          int    `json:"score"`
}

func Query(idx []catalog.SearchDocument, q string, limit int) []Result {
	terms := strings.Fields(strings.ToLower(q))
	if len(terms) == 0 {
		return nil
	}
	out := []Result{}
	for _, d := range idx {
		score := 0
		hay := []struct {
			s string
			w int
		}{{d.RepositoryName, 10}, {d.Namespace, 8}, {strings.Join(d.Tags, " "), 7}, {d.Team, 6}, {d.Language, 5}, {d.Headings, 4}, {d.Body, 1}}
		for _, t := range terms {
			for _, h := range hay {
				score += strings.Count(strings.ToLower(h.s), t) * h.w
			}
		}
		if score > 0 {
			out = append(out, Result{ProjectID: d.ProjectID, RepositoryName: d.RepositoryName, Namespace: d.Namespace, Branch: d.Branch, BranchSlug: d.BranchSlug, Snippet: snippet(d.Body, terms[0]), Score: score})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	if limit > 0 && len(out) > limit {
		return out[:limit]
	}
	return out
}
func snippet(s, t string) string {
	ls := strings.ToLower(s)
	i := strings.Index(ls, t)
	if i < 0 {
		if len(s) > 180 {
			return s[:180]
		}
		return s
	}
	a := i - 80
	if a < 0 {
		a = 0
	}
	b := i + 120
	if b > len(s) {
		b = len(s)
	}
	return strings.TrimSpace(s[a:b])
}
