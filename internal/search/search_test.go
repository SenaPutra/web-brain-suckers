package search

import (
	"brain-sucker-web/internal/catalog"
	"testing"
)

func TestQueryRanksNameAboveBody(t *testing.T) {
	idx := []catalog.SearchDocument{{ProjectID: "1", RepositoryName: "redis-cache", Body: "x"}, {ProjectID: "2", RepositoryName: "other", Body: "redis redis"}}
	got := Query(idx, "redis", 10)
	if got[0].ProjectID != "1" {
		t.Fatalf("wrong top: %#v", got)
	}
}
