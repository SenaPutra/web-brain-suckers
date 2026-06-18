package catalog

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"testing"
)

func TestParseArchiveToleratesBrokenEntries(t *testing.T) {
	var b bytes.Buffer
	gz := gzip.NewWriter(&b)
	tw := tar.NewWriter(gz)
	add := func(n, s string) {
		_ = tw.WriteHeader(&tar.Header{Name: "root/" + n, Mode: 0600, Size: int64(len(s))})
		_, _ = tw.Write([]byte(s))
	}
	meta := `{"project_id":"1","name":"api","path_with_namespace":"org/api","namespace":"org","source_url":"https://gitlab/org/api","source_branch":"main","source_ref":"main","source_commit_sha":"abc","team":"Core","language":"Go","tags":["Go","backend"],"storage_scope":"canonical","is_default_branch":true,"synced_at":"2026-06-18T11:20:00Z"}`
	add("repositories/1/metadata.json", meta)
	add("repositories/1/README.md", "# API\nredis docs")
	add("repositories/1/branches/dev/metadata.json", `{"project_id":"1","source_branch":"dev","source_commit_sha":"def","storage_scope":"branch"}`)
	add("repositories/1/branches/dev/README.md", "# Dev")
	add("repositories/2/metadata.json", "{")
	tw.Close()
	gz.Close()
	snap, err := ParseArchive(bytes.NewReader(b.Bytes()), 2097152, "sha")
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Repositories) != 1 {
		t.Fatalf("repos=%d", len(snap.Repositories))
	}
	if len(snap.Repositories[0].Branches) != 1 {
		t.Fatal("branch missing")
	}
	if snap.Diagnostics.InvalidMetadata != 1 {
		t.Fatal("invalid metadata not recorded")
	}
}
