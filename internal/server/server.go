package server

import (
	"brain-sucker-web/internal/cache"
	"brain-sucker-web/internal/catalog"
	"brain-sucker-web/internal/search"
	"context"
	"embed"
	"errors"
	"github.com/gin-gonic/gin"
	"io/fs"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed static/*
var embedded embed.FS

type Server struct {
	r     *gin.Engine
	c     *cache.Manager
	admin string
}

func New(c *cache.Manager, admin string, cors []string) *Server {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), corsMW(cors))
	s := &Server{r: r, c: c, admin: admin}
	s.routes()
	return s
}
func (s *Server) Handler() http.Handler { return s.r }
func (s *Server) routes() {
	s.r.GET("/health/live", func(c *gin.Context) { c.JSON(200, gin.H{"status": "alive"}) })
	s.r.GET("/health/ready", func(c *gin.Context) {
		if s.c.Snapshot() == nil {
			c.JSON(503, gin.H{"status": "not_ready"})
			return
		}
		c.JSON(200, gin.H{"status": "ready"})
	})
	api := s.r.Group("/api/v1")
	api.GET("/dashboard", s.dashboard)
	api.GET("/repositories", s.repositories)
	api.GET("/repositories/:id", s.repository)
	api.GET("/repositories/:id/readme", s.readme)
	api.GET("/repositories/:id/branches/:slug/readme", s.branchReadme)
	api.GET("/search", s.search)
	api.GET("/filters", s.filters)
	api.GET("/diagnostics", s.diagnostics)
	api.POST("/cache/refresh", s.refresh)
	sub, _ := fs.Sub(embedded, "static")
	s.r.StaticFS("/assets", http.FS(mustSub(sub, "assets")))
	s.r.NoRoute(func(c *gin.Context) {
		b, err := fs.ReadFile(sub, "index.html")
		if err != nil {
			c.String(404, "frontend not built")
			return
		}
		c.Data(200, "text/html; charset=utf-8", b)
	})
}
func mustSub(f fs.FS, d string) fs.FS {
	x, err := fs.Sub(f, d)
	if err != nil {
		return f
	}
	return x
}
func snap(c *gin.Context, m *cache.Manager) *catalog.CatalogSnapshot {
	s := m.Snapshot()
	if s == nil {
		c.JSON(503, gin.H{"error": "No README has been sucked yet."})
		return nil
	}
	return s
}
func (s *Server) dashboard(c *gin.Context) {
	sn := snap(c, s.c)
	if sn == nil {
		return
	}
	teams, langs, tags := sets(sn.Repositories)
	docs, branches := 0, 0
	recent := append([]catalog.Repository{}, sn.Repositories...)
	for _, r := range sn.Repositories {
		if r.Canonical != nil {
			docs++
		}
		docs += len(r.Branches)
		branches += len(r.Branches)
	}
	sort.Slice(recent, func(i, j int) bool { return recent[i].LatestSyncedAt.After(recent[j].LatestSyncedAt) })
	if len(recent) > 8 {
		recent = recent[:8]
	}
	stale := filterStale(sn.Repositories, 30)
	c.JSON(200, gin.H{"total_repositories": len(sn.Repositories), "total_readme_documents": docs, "total_branches": branches, "total_teams": len(teams), "total_languages": len(langs), "recently_updated": recent, "stale_repositories": stale, "cache": s.c.Status(), "top_tags": tags})
}
func (s *Server) repositories(c *gin.Context) {
	sn := snap(c, s.c)
	if sn == nil {
		return
	}
	q := strings.ToLower(c.Query("q"))
	list := []catalog.Repository{}
	for _, r := range sn.Repositories {
		if q != "" && !strings.Contains(strings.ToLower(r.Name+" "+r.PathWithNamespace+" "+r.Team+" "+r.Language+" "+strings.Join(r.Tags, " ")), q) {
			continue
		}
		if v := c.Query("team"); v != "" && r.Team != v {
			continue
		}
		if v := c.Query("language"); v != "" && r.Language != v {
			continue
		}
		if v := c.Query("tag"); v != "" && !has(r.Tags, v) {
			continue
		}
		list = append(list, r)
	}
	sortRepos(list, c.DefaultQuery("sort", "name"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	ps, _ := strconv.Atoi(c.DefaultQuery("page_size", "24"))
	if ps < 1 || ps > 100 {
		ps = 24
	}
	start := (page - 1) * ps
	if start > len(list) {
		start = len(list)
	}
	end := start + ps
	if end > len(list) {
		end = len(list)
	}
	c.JSON(200, gin.H{"items": list[start:end], "total": len(list), "page": page, "page_size": ps})
}
func (s *Server) repository(c *gin.Context) {
	sn := snap(c, s.c)
	if sn == nil {
		return
	}
	r, ok := sn.RepositoryByID[c.Param("id")]
	if !ok {
		c.JSON(404, gin.H{"error": "repository not found"})
		return
	}
	c.JSON(200, r)
}
func (s *Server) readme(c *gin.Context) {
	sn := snap(c, s.c)
	if sn == nil {
		return
	}
	r, ok := sn.RepositoryByID[c.Param("id")]
	if !ok || r.Canonical == nil {
		c.JSON(404, gin.H{"error": "readme not found"})
		return
	}
	c.JSON(200, r.Canonical)
}
func (s *Server) branchReadme(c *gin.Context) {
	sn := snap(c, s.c)
	if sn == nil {
		return
	}
	r := sn.RepositoryByID[c.Param("id")]
	for _, b := range r.Branches {
		if b.BranchSlug == c.Param("slug") || b.Branch == c.Param("slug") {
			c.JSON(200, b)
			return
		}
	}
	c.JSON(404, gin.H{"error": "branch readme not found"})
}
func (s *Server) search(c *gin.Context) {
	sn := snap(c, s.c)
	if sn == nil {
		return
	}
	c.JSON(200, gin.H{"items": search.Query(sn.SearchIndex, c.Query("q"), 20)})
}
func (s *Server) filters(c *gin.Context) {
	sn := snap(c, s.c)
	if sn == nil {
		return
	}
	teams, langs, tags := sets(sn.Repositories)
	c.JSON(200, gin.H{"teams": teams, "languages": langs, "tags": tags})
}
func (s *Server) diagnostics(c *gin.Context) {
	sn := snap(c, s.c)
	st := s.c.Status()
	if sn != nil {
		st["diagnostics"] = sn.Diagnostics
	}
	st["manual_refresh_enabled"] = s.admin != ""
	c.JSON(200, st)
}
func (s *Server) refresh(c *gin.Context) {
	if s.admin == "" {
		c.JSON(403, gin.H{"error": "manual refresh disabled"})
		return
	}
	if c.GetHeader("X-Brain-Sucker-Admin-Token") != s.admin {
		c.JSON(401, gin.H{"error": "unauthorized"})
		return
	}
	go s.c.Refresh(context.Background(), true)
	c.JSON(202, gin.H{"status": "feeding"})
}
func sets(rs []catalog.Repository) ([]string, []string, []string) {
	tm, lm, gm := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, r := range rs {
		if r.Team != "" {
			tm[r.Team] = true
		}
		if r.Language != "" {
			lm[r.Language] = true
		}
		for _, t := range r.Tags {
			gm[t] = true
		}
	}
	return keys(tm), keys(lm), keys(gm)
}
func keys(m map[string]bool) []string {
	o := []string{}
	for k := range m {
		o = append(o, k)
	}
	sort.Strings(o)
	return o
}
func has(a []string, v string) bool {
	for _, x := range a {
		if x == v {
			return true
		}
	}
	return false
}
func sortRepos(r []catalog.Repository, by string) {
	sort.Slice(r, func(i, j int) bool {
		switch by {
		case "updated_desc":
			return r[i].LatestSyncedAt.After(r[j].LatestSyncedAt)
		case "updated_asc":
			return r[i].LatestSyncedAt.Before(r[j].LatestSyncedAt)
		case "team":
			return r[i].Team < r[j].Team
		case "language":
			return r[i].Language < r[j].Language
		default:
			return strings.ToLower(r[i].Name) < strings.ToLower(r[j].Name)
		}
	})
}
func filterStale(rs []catalog.Repository, days int) []catalog.Repository {
	cut := time.Now().AddDate(0, 0, -days)
	o := []catalog.Repository{}
	for _, r := range rs {
		if !r.LatestSyncedAt.IsZero() && r.LatestSyncedAt.Before(cut) {
			o = append(o, r)
		}
	}
	if len(o) > 8 {
		return o[:8]
	}
	return o
}
func corsMW(allowed []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		o := c.GetHeader("Origin")
		for _, a := range allowed {
			if strings.TrimSpace(a) == o {
				c.Header("Access-Control-Allow-Origin", o)
			}
		}
		c.Header("Access-Control-Allow-Headers", "Content-Type, X-Brain-Sucker-Admin-Token")
		c.Header("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

var _ = errors.New
