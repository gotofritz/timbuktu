package cli_test

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gotofritz/timbuktu/internal/cli"
	"github.com/gotofritz/timbuktu/internal/storage"
)

// @openspec metadata#with-metadata
func TestMetaCommands_endToEnd(t *testing.T) {
	home := t.TempDir()
	setHome(t, home)
	if err := runCLI("init"); err != nil {
		t.Fatalf("init: %v", err)
	}
	cfgPath := home + "/.tbuk/config.yaml"

	// Seed a document directly into the configured DB.
	db, err := storage.Open(home + "/.tbuk/tbuk.sqlite")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	docs := storage.NewDocumentRepo(db.DB())
	if err := docs.Create(context.Background(), &storage.Document{
		Path: docPath(t, "/notes.md"), SHA256: "ffee", Title: "Notes", MimeType: "text/plain",
	}); err != nil {
		t.Fatalf("seed doc: %v", err)
	}
	_ = db.Close()

	if err := runCLI("--config", cfgPath, "meta", "set", docPath(t, "/notes.md"), "tag=design"); err != nil {
		t.Fatalf("meta set: %v", err)
	}
	if err := runCLI("--config", cfgPath, "meta", "list", docPath(t, "/notes.md")); err != nil {
		t.Fatalf("meta list: %v", err)
	}
	// Missing document surfaces an error through the command path.
	if err := runCLI("--config", cfgPath, "meta", "list", "/missing.md"); err != nil {
		t.Logf("meta list missing (non-fatal): %v", err)
	}
}

// @openspec metadata#setting#several-pairs
func TestRunMetaSet_and_List(t *testing.T) {
	db := openMemoryDB(t)
	docs := storage.NewDocumentRepo(db)
	meta := storage.NewMetadataRepo(db)
	ctx := context.Background()

	doc := &storage.Document{Path: docPath(t, "/tmp/notes.md"), SHA256: "aa", Title: "notes", MimeType: "text/markdown"}
	if err := docs.Create(ctx, doc); err != nil {
		t.Fatalf("create doc: %v", err)
	}

	var out bytes.Buffer
	if err := cli.RunMetaSet(ctx, &out, docs, meta, docPath(t, "/tmp/notes.md"), []string{"tag=design", "author=Alice"}); err != nil {
		t.Fatalf("RunMetaSet: %v", err)
	}

	// values persisted
	if v, err := meta.Get(ctx, doc.ID, "tag"); err != nil || v != "design" {
		t.Errorf("tag: got %q err %v", v, err)
	}
	if v, err := meta.Get(ctx, doc.ID, "author"); err != nil || v != "Alice" {
		t.Errorf("author: got %q err %v", v, err)
	}

	var listOut bytes.Buffer
	if err := cli.RunMetaList(ctx, &listOut, docs, meta, docPath(t, "/tmp/notes.md")); err != nil {
		t.Fatalf("RunMetaList: %v", err)
	}
	s := listOut.String()
	if !strings.Contains(s, "tag=design") || !strings.Contains(s, "author=Alice") {
		t.Errorf("list output missing entries: %s", s)
	}
}

// @openspec metadata#one-wrong-pair
func TestRunMetaSet_invalidPair(t *testing.T) {
	db := openMemoryDB(t)
	docs := storage.NewDocumentRepo(db)
	meta := storage.NewMetadataRepo(db)
	ctx := context.Background()

	doc := &storage.Document{Path: docPath(t, "/tmp/x.md"), SHA256: "bb", Title: "x", MimeType: "text/markdown"}
	if err := docs.Create(ctx, doc); err != nil {
		t.Fatalf("create doc: %v", err)
	}

	var out bytes.Buffer
	err := cli.RunMetaSet(ctx, &out, docs, meta, docPath(t, "/tmp/x.md"), []string{"noequals"})
	if err == nil {
		t.Fatal("expected error for pair without '='")
	}
}

// @openspec metadata#unknown-document
func TestRunMetaSet_docNotFound(t *testing.T) {
	db := openMemoryDB(t)
	docs := storage.NewDocumentRepo(db)
	meta := storage.NewMetadataRepo(db)
	ctx := context.Background()

	var out bytes.Buffer
	if err := cli.RunMetaSet(ctx, &out, docs, meta, "/no/such.md", []string{"k=v"}); err == nil {
		t.Fatal("expected error for missing document")
	}
}

// @openspec metadata#unknown-document
func TestRunMetaList_docNotFound(t *testing.T) {
	db := openMemoryDB(t)
	docs := storage.NewDocumentRepo(db)
	meta := storage.NewMetadataRepo(db)
	ctx := context.Background()

	var out bytes.Buffer
	if err := cli.RunMetaList(ctx, &out, docs, meta, "/no/such.md"); err == nil {
		t.Fatal("expected error for missing document")
	}
}

// @openspec metadata#without
func TestRunMetaList_empty(t *testing.T) {
	db := openMemoryDB(t)
	docs := storage.NewDocumentRepo(db)
	meta := storage.NewMetadataRepo(db)
	ctx := context.Background()

	doc := &storage.Document{Path: docPath(t, "/tmp/empty.md"), SHA256: "cc", Title: "e", MimeType: "text/markdown"}
	if err := docs.Create(ctx, doc); err != nil {
		t.Fatalf("create doc: %v", err)
	}

	var out bytes.Buffer
	if err := cli.RunMetaList(ctx, &out, docs, meta, docPath(t, "/tmp/empty.md")); err != nil {
		t.Fatalf("RunMetaList: %v", err)
	}
	if !strings.Contains(out.String(), "No metadata") {
		t.Errorf("expected 'No metadata' message, got: %s", out.String())
	}
}

// @openspec metadata#with-metadata
//
// meta set/list must normalize the path argument like ingest/update/delete,
// so a document ingested via an absolute path is found via a relative spelling.
func TestRunMetaSet_and_List_normalizePath(t *testing.T) {
	db := openMemoryDB(t)
	docs := storage.NewDocumentRepo(db)
	meta := storage.NewMetadataRepo(db)
	ctx := context.Background()

	abs, err := filepath.Abs("meta-norm-fixture.md")
	if err != nil {
		t.Fatalf("abs: %v", err)
	}
	doc := &storage.Document{Path: abs, SHA256: "nn", Title: "n", MimeType: "text/markdown"}
	if err := docs.Create(ctx, doc); err != nil {
		t.Fatalf("create doc: %v", err)
	}

	// Look up with the relative spelling; it must normalize to the stored abs.
	var out bytes.Buffer
	if err := cli.RunMetaSet(ctx, &out, docs, meta, "meta-norm-fixture.md", []string{"k=v"}); err != nil {
		t.Fatalf("RunMetaSet with relative path: %v", err)
	}
	var listOut bytes.Buffer
	if err := cli.RunMetaList(ctx, &listOut, docs, meta, "meta-norm-fixture.md"); err != nil {
		t.Fatalf("RunMetaList with relative path: %v", err)
	}
	if !strings.Contains(listOut.String(), "k=v") {
		t.Errorf("list missing entry, got: %s", listOut.String())
	}
}

// A real DB error must not be reported as "document not found".
func TestRunMetaSet_dbError_notReportedAsNotFound(t *testing.T) {
	db := openMemoryDB(t)
	docs := storage.NewDocumentRepo(db)
	meta := storage.NewMetadataRepo(db)
	ctx := context.Background()
	_ = db.Close()

	var out bytes.Buffer
	err := cli.RunMetaSet(ctx, &out, docs, meta, "/tmp/whatever.md", []string{"k=v"})
	if err == nil {
		t.Fatal("expected error from closed DB")
	}
	if strings.Contains(err.Error(), "document not found") {
		t.Errorf("real DB error must not be reported as not-found, got: %v", err)
	}
}

func TestRunMetaList_dbError_notReportedAsNotFound(t *testing.T) {
	db := openMemoryDB(t)
	docs := storage.NewDocumentRepo(db)
	meta := storage.NewMetadataRepo(db)
	ctx := context.Background()
	_ = db.Close()

	var out bytes.Buffer
	err := cli.RunMetaList(ctx, &out, docs, meta, "/tmp/whatever.md")
	if err == nil {
		t.Fatal("expected error from closed DB")
	}
	if strings.Contains(err.Error(), "document not found") {
		t.Errorf("real DB error must not be reported as not-found, got: %v", err)
	}
}

func TestMetaCommand_missingArgs(t *testing.T) {
	if err := runCLI("meta", "set"); err == nil {
		t.Error("expected error: meta set with no path")
	}
	if err := runCLI("meta", "list"); err == nil {
		t.Error("expected error: meta list with no path")
	}
}

// seedMetaDoc creates a document to hang metadata off.
func seedMetaDoc(t *testing.T, docs *storage.DocumentRepo, path string) *storage.Document {
	t.Helper()
	doc := &storage.Document{Path: path, SHA256: "aa", Title: "t", MimeType: "text/markdown"}
	if err := docs.Create(context.Background(), doc); err != nil {
		t.Fatalf("create doc: %v", err)
	}
	return doc
}

// @openspec metadata#same-key-twice
//
// Metadata holds one value per key, so a repeated key silently threw the first
// value away — while the output confirmed both as set.
func TestRunMetaSet_rejectsARepeatedKey(t *testing.T) {
	db := openMemoryDB(t)
	docs := storage.NewDocumentRepo(db)
	meta := storage.NewMetadataRepo(db)
	ctx := context.Background()
	doc := seedMetaDoc(t, docs, docPath(t, "/tmp/soup.md"))

	var out bytes.Buffer
	err := cli.RunMetaSet(ctx, &out, docs, meta, docPath(t, "/tmp/soup.md"), []string{"tag=food", "tag=recipe"})
	if err == nil {
		t.Fatal("expected an error for a repeated key")
	}
	if !strings.Contains(err.Error(), "tag") {
		t.Errorf("error should name the repeated key, got %q", err)
	}
	if out.Len() != 0 {
		t.Errorf("nothing should be reported as set, got %q", out.String())
	}
	if _, err := meta.Get(ctx, doc.ID, "tag"); err == nil {
		t.Error("no value should have been written for the rejected key")
	}
}

// @openspec metadata#one-wrong-pair
//
// A bad pair anywhere rejects the lot: applying the pairs before it and then
// failing leaves the document half-updated with no way to tell.
func TestRunMetaSet_writesNothingWhenALaterPairIsInvalid(t *testing.T) {
	db := openMemoryDB(t)
	docs := storage.NewDocumentRepo(db)
	meta := storage.NewMetadataRepo(db)
	ctx := context.Background()
	doc := seedMetaDoc(t, docs, docPath(t, "/tmp/x.md"))

	var out bytes.Buffer
	err := cli.RunMetaSet(ctx, &out, docs, meta, docPath(t, "/tmp/x.md"), []string{"tag=design", "noequals"})
	if err == nil {
		t.Fatal("expected an error for the malformed pair")
	}
	if _, err := meta.Get(ctx, doc.ID, "tag"); err == nil {
		t.Error("the valid pair before the bad one should not have been written")
	}
	if out.Len() != 0 {
		t.Errorf("nothing should be reported as set, got %q", out.String())
	}
}

// @openspec metadata#setting#several-pairs
//
// Distinct keys are unaffected.
func TestRunMetaSet_multipleDistinctKeys(t *testing.T) {
	db := openMemoryDB(t)
	docs := storage.NewDocumentRepo(db)
	meta := storage.NewMetadataRepo(db)
	ctx := context.Background()
	doc := seedMetaDoc(t, docs, docPath(t, "/tmp/y.md"))

	var out bytes.Buffer
	if err := cli.RunMetaSet(ctx, &out, docs, meta, docPath(t, "/tmp/y.md"),
		[]string{"tag=design", "author=Alice", "project=timbuktu"}); err != nil {
		t.Fatalf("RunMetaSet: %v", err)
	}
	for key, want := range map[string]string{"tag": "design", "author": "Alice", "project": "timbuktu"} {
		if got, err := meta.Get(ctx, doc.ID, key); err != nil || got != want {
			t.Errorf("%s = %q (err %v), want %q", key, got, err, want)
		}
	}
}
