package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/looomix/tvbox-configs/internal/model"
)

func TestWriteArtifactsEntryFilesRefresh(t *testing.T) {
	dir := t.TempDir()
	stamp := "2026-11-30T09:00:00Z"
	if err := writeArtifacts(dir, "looomix", "TVbox-Configs", "main", nil, stamp); err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	firstIndex := read("index.json")
	var idx model.Index
	if err := json.Unmarshal([]byte(firstIndex), &idx); err != nil {
		t.Fatal(err)
	}
	if idx.UpdatedAt != stamp {
		t.Fatalf("index updated_at = %q, want %q", idx.UpdatedAt, stamp)
	}
	if len(idx.Urls) != 5 {
		t.Fatalf("index urls = %d, want 5", len(idx.Urls))
	}
	var mf model.MirrorFile
	if err := json.Unmarshal([]byte(read("mirror.json")), &mf); err != nil {
		t.Fatal(err)
	}
	if len(mf.Files) == 0 || len(mf.Files[0].Mirrors) != len(idx.Urls) {
		t.Fatalf("mirror routes and index urls disagree")
	}
	for i, m := range mf.Files[0].Mirrors {
		if idx.Urls[i].Name != m.Name || idx.Urls[i].URL != m.URL {
			t.Fatalf("route %d mismatch: %+v vs %+v", i, idx.Urls[i], m)
		}
	}
	firstTXT := read("tvbox.txt")
	if !strings.Contains(firstTXT, "# 更新于 2026-11-30 09:00:00 UTC") {
		t.Fatalf("tvbox.txt missing publish stamp: %q", firstTXT)
	}
	if lines := strings.Count(firstTXT, "\n"); lines != 7 {
		t.Fatalf("tvbox.txt lines = %d, want 7 (2 comments + 5 routes)", lines)
	}
	for _, m := range mf.Files[0].Mirrors {
		if !strings.Contains(firstTXT, m.Name+","+m.URL) {
			t.Fatalf("tvbox.txt missing route %s", m.Name)
		}
	}

	// A later publish must change both entry files, so git shows one coherent
	// refresh across every artifact instead of stale timestamps.
	next := "2026-12-01T09:00:00Z"
	if err := writeArtifacts(dir, "looomix", "TVbox-Configs", "main", nil, next); err != nil {
		t.Fatal(err)
	}
	if second := read("index.json"); second == firstIndex || !strings.Contains(second, next) {
		t.Fatalf("index.json did not refresh")
	}
	if second := read("tvbox.txt"); !strings.Contains(second, "2026-12-01 09:00:00 UTC") || second == firstTXT {
		t.Fatalf("tvbox.txt did not refresh")
	}
}
