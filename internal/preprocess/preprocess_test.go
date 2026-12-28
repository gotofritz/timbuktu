package preprocess_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gotofritz/timbuktu/internal/preprocess"
)

// ── DetectMIME ────────────────────────────────────────────────────────────────

// @openspec text-extraction#known-type
func TestDetectMIME(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"doc.md", "text/markdown"},
		{"doc.markdown", "text/markdown"},
		{"doc.html", "text/html"},
		{"doc.htm", "text/html"},
		{"doc.txt", "text/plain"},
		{"doc.pdf", "application/pdf"},
		{"doc.xyz", "application/octet-stream"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := preprocess.DetectMIME(tt.path)
			if got != tt.want {
				t.Errorf("DetectMIME(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}

// ── NewExtractor ──────────────────────────────────────────────────────────────

// @openspec text-extraction#unknown-type
func TestNewExtractor_unknown_mime(t *testing.T) {
	_, err := preprocess.NewExtractor("application/unknown")
	if err == nil {
		t.Error("expected error for unknown MIME type, got nil")
	}
}

// ── MarkdownExtractor ─────────────────────────────────────────────────────────

// @openspec text-extraction#frontmatter
func TestMarkdownExtractor_strips_frontmatter(t *testing.T) {
	input := "---\ntitle: Test\nauthor: Alice\n---\n\nHello world."
	got := mustExtract(t, "text/markdown", input)
	if strings.Contains(got, "title:") {
		t.Errorf("frontmatter not stripped; got %q", got)
	}
	if !strings.Contains(got, "Hello world.") {
		t.Errorf("body missing; got %q", got)
	}
}

// @openspec text-extraction#code
//
// The fence is the only mark saying which bytes are code. Search text is
// derived from a chunk downstream (internal/searchtext), and without the fence
// it cannot tell a poll loop from a paragraph — so extraction keeps the marker
// instead of handing on an undifferentiated wall of text.
func TestMarkdownExtractor_keeps_code_fence_markers(t *testing.T) {
	input := "Text.\n\n```go\nfmt.Println(\"hello\")\n```\n\nMore text."
	got := mustExtract(t, "text/markdown", input)
	if !strings.Contains(got, "```go") {
		t.Errorf("opening fence and its language tag not kept; got %q", got)
	}
	if strings.Count(got, "```") != 2 {
		t.Errorf("both fences should survive; got %q", got)
	}
	if !strings.Contains(got, `fmt.Println("hello")`) {
		t.Errorf("code content missing; got %q", got)
	}
}

// @openspec text-extraction#emphasis
func TestMarkdownExtractor_strips_inline_markup(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"bold_asterisk", "Hello **world**.", "Hello world."},
		{"italic_underscore", "Hello _world_.", "Hello world."},
		{"inline_code", "Hello `world`.", "Hello `world`."},
		{"heading", "# Hello World", "Hello World"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strings.TrimSpace(mustExtract(t, "text/markdown", tt.input))
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// @openspec text-extraction#names-with-punctuation
//
// Software notes are full of terms whose punctuation is the term:
// main_consumption, __init__, check-ci. Markdown's inline markup rules must not
// eat them — the old `_(.+?)_` italic pass welded two snake_case identifiers
// into one whenever a line held both (issue #134).
func TestMarkdownExtractor_preserves_punctuation_in_terms(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "two inline code terms on one line",
			input: "The `main_consumption` field and the `total_output` count.",
			want:  "The `main_consumption` field and the `total_output` count.",
		},
		{
			name:  "single inline code term",
			input: "Set `main_consumption` to zero.",
			want:  "Set `main_consumption` to zero.",
		},
		{
			name:  "snake_case in the text flow, no backticks",
			input: "snake_case_name in prose and another_one here.",
			want:  "snake_case_name in prose and another_one here.",
		},
		{
			name:  "dunder term",
			input: "Call `__init__` first.",
			want:  "Call `__init__` first.",
		},
		{
			name:  "inline code holding markup characters",
			input: "Run `make check-ci` and `a**b**c`.",
			want:  "Run `make check-ci` and `a**b**c`.",
		},
		{
			name:  "fenced block keeps its identifiers",
			input: "```go\nvar main_consumption, total_output int\n```",
			want:  "```go\nvar main_consumption, total_output int\n```",
		},
		{
			name:  "fenced block keeps emphasis characters",
			input: "```\na = _b_ + c_d\n```",
			want:  "```\na = _b_ + c_d\n```",
		},
		{
			name:  "fenced block keeps comment lines",
			input: "```bash\n# install\nmake check-ci\n```",
			want:  "```bash\n# install\nmake check-ci\n```",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strings.TrimSpace(mustExtract(t, "text/markdown", tt.input))
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// @openspec text-extraction#emphasis
//
// Protecting terms must not cost emphasis stripping: an underscore that sits at
// a word boundary is still markup.
func TestMarkdownExtractor_still_strips_underscore_emphasis(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"single run", "Hello _world_.", "Hello world."},
		{"two runs on a line", "Hello _world_ and _there_.", "Hello world and there."},
		{"emphasis beside an identifier", "The _real_ value_x is set.", "The real value_x is set."},
		{"unclosed marker is left alone", "A _lone marker here.", "A _lone marker here."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strings.TrimSpace(mustExtract(t, "text/markdown", tt.input))
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// @openspec text-extraction#names-with-punctuation
//
// A whole note rather than one construct: the segments a document is cut into
// have to come back together with its spacing intact.
func TestMarkdownExtractor_document_round_trip(t *testing.T) {
	input := "---\ntitle: Notes\n---\n\n" +
		"# Metering\n\n" +
		"The `main_consumption` register and the `total_output` register are **separate**.\n\n" +
		"```go\nfunc read_meter() (main_consumption, total_output int) {\n" +
		"\t// _both_ registers\n\treturn 0, 0\n}\n```\n\n" +
		"See also snake_case_name and _emphasis_ in the flow.\n"
	want := "Metering\n\n" +
		"The `main_consumption` register and the `total_output` register are separate.\n\n" +
		"```go\nfunc read_meter() (main_consumption, total_output int) {\n" +
		"\t// _both_ registers\n\treturn 0, 0\n}\n```\n\n" +
		"See also snake_case_name and emphasis in the flow."

	got := mustExtract(t, "text/markdown", input)
	if got != want {
		t.Errorf("got:\n%q\nwant:\n%q", got, want)
	}
}

// ── HTMLExtractor ─────────────────────────────────────────────────────────────

// @openspec text-extraction#a-page
func TestHTMLExtractor_strips_tags(t *testing.T) {
	input := "<h1>Hello</h1><p>World</p>"
	got := mustExtract(t, "text/html", input)
	if strings.Contains(got, "<") || strings.Contains(got, ">") {
		t.Errorf("HTML tags not stripped; got %q", got)
	}
	if !strings.Contains(got, "Hello") || !strings.Contains(got, "World") {
		t.Errorf("text content missing; got %q", got)
	}
}

// @openspec text-extraction#a-page
func TestHTMLExtractor_decodes_entities(t *testing.T) {
	input := "<p>Hello &amp; World &lt;3&gt;</p>"
	got := mustExtract(t, "text/html", input)
	if strings.Contains(got, "&amp;") || strings.Contains(got, "&lt;") || strings.Contains(got, "&gt;") {
		t.Errorf("entities not decoded; got %q", got)
	}
	if !strings.Contains(got, "&") {
		t.Errorf("decoded & missing; got %q", got)
	}
}

// ── PlainTextExtractor ────────────────────────────────────────────────────────

// @openspec text-extraction#known-type
func TestPlainTextExtractor_passthrough(t *testing.T) {
	input := "Hello, world!\nLine two."
	got := mustExtract(t, "text/plain", input)
	if got != input {
		t.Errorf("got %q, want %q", got, input)
	}
}

// ── PDFExtractor ──────────────────────────────────────────────────────────────

// @openspec text-extraction#known-type
func TestPDFExtractor_extracts_text(t *testing.T) {
	data, err := os.ReadFile("testdata/sample.pdf")
	if err != nil {
		t.Skip("testdata/sample.pdf not found; skipping PDF extraction test")
	}
	ex, err := preprocess.NewExtractor("application/pdf")
	if err != nil {
		t.Fatalf("NewExtractor: %v", err)
	}
	got, err := ex.Extract(context.Background(), bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if strings.TrimSpace(got) == "" {
		t.Error("expected non-empty text from PDF")
	}
}

// ── SHA256 ────────────────────────────────────────────────────────────────────

func TestHashReader_known_input(t *testing.T) {
	input := "hello world"
	h := sha256.Sum256([]byte(input))
	want := fmt.Sprintf("%x", h)

	got, err := preprocess.HashReader(strings.NewReader(input))
	if err != nil {
		t.Fatalf("HashReader: %v", err)
	}
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestHashFile_known_file(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "hash-*.txt")
	if err != nil {
		t.Fatal(err)
	}
	content := "known content"
	if _, err := f.WriteString(content); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	h := sha256.Sum256([]byte(content))
	want := fmt.Sprintf("%x", h)

	got, err := preprocess.HashFile(f.Name())
	if err != nil {
		t.Fatalf("HashFile: %v", err)
	}
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// ── Extract ───────────────────────────────────────────────────────────────────

// @openspec text-extraction#known-type
func TestExtract_markdown(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "*.md")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("# Title\n\nHello world.")
	_ = f.Close()

	text, mime, sha, err := preprocess.Extract(context.Background(), f.Name())
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if mime != "text/markdown" {
		t.Errorf("mime = %q, want text/markdown", mime)
	}
	if sha == "" {
		t.Error("sha empty")
	}
	if !strings.Contains(text, "Hello world.") {
		t.Errorf("text missing content; got %q", text)
	}
}

// @openspec text-extraction#unknown-type
func TestExtract_unknownMIME(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "*.xyz")
	if err != nil {
		t.Fatal(err)
	}
	_ = f.Close()

	_, _, _, err = preprocess.Extract(context.Background(), f.Name())
	if err == nil {
		t.Error("expected error for unknown MIME type")
	}
}

// ── ExtractToFile ─────────────────────────────────────────────────────────────

func TestExtractToFile_savesText(t *testing.T) {
	src, err := os.CreateTemp(t.TempDir(), "*.txt")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = src.WriteString("plain text content here")
	_ = src.Close()

	outDir := t.TempDir()
	savedPath, err := preprocess.ExtractToFile(context.Background(), src.Name(), outDir)
	if err != nil {
		t.Fatalf("ExtractToFile: %v", err)
	}
	data, err := os.ReadFile(savedPath)
	if err != nil {
		t.Fatalf("read saved file: %v", err)
	}
	if !strings.Contains(string(data), "plain text content here") {
		t.Errorf("saved file missing content; got %q", string(data))
	}
}

// @openspec text-extraction#saving
func TestExtractToFile_filenameIsSHA256(t *testing.T) {
	src, err := os.CreateTemp(t.TempDir(), "*.txt")
	if err != nil {
		t.Fatal(err)
	}
	content := "deterministic content"
	_, _ = src.WriteString(content)
	_ = src.Close()

	h := sha256.Sum256([]byte(content))
	wantSHA := fmt.Sprintf("%x", h)

	outDir := t.TempDir()
	savedPath, err := preprocess.ExtractToFile(context.Background(), src.Name(), outDir)
	if err != nil {
		t.Fatalf("ExtractToFile: %v", err)
	}
	base := filepath.Base(savedPath)
	if base != preprocess.CacheName(wantSHA) {
		t.Errorf("filename = %q, want %q", base, preprocess.CacheName(wantSHA))
	}
	if !strings.HasPrefix(base, wantSHA+".") {
		t.Errorf("filename = %q, want it addressed by the content hash %q", base, wantSHA)
	}
}

// @openspec text-extraction#no-folder-yet
func TestExtractToFile_createsOutputDir(t *testing.T) {
	src, err := os.CreateTemp(t.TempDir(), "*.txt")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = src.WriteString("some content")
	_ = src.Close()

	outDir := filepath.Join(t.TempDir(), "nested", "extracted")
	_, err = preprocess.ExtractToFile(context.Background(), src.Name(), outDir)
	if err != nil {
		t.Fatalf("ExtractToFile: %v", err)
	}
	if _, err := os.Stat(outDir); os.IsNotExist(err) {
		t.Error("output dir not created")
	}
}

func TestHashFile_missing(t *testing.T) {
	if _, err := preprocess.HashFile(filepath.Join(t.TempDir(), "nope.txt")); err == nil {
		t.Error("want error for missing file")
	}
}

// @openspec text-extraction#missing-file
func TestExtract_missingFile(t *testing.T) {
	// Unknown extension resolves to a known MIME, but the file is absent, so
	// HashFile must surface the error.
	if _, _, _, err := preprocess.Extract(context.Background(), filepath.Join(t.TempDir(), "gone.txt")); err == nil {
		t.Error("want error for missing file")
	}
}

func TestExtractToFile_missingSource(t *testing.T) {
	if _, err := preprocess.ExtractToFile(context.Background(), filepath.Join(t.TempDir(), "gone.txt"), t.TempDir()); err == nil {
		t.Error("want error for missing source")
	}
}

func TestExtractToFile_mkdirFails(t *testing.T) {
	src, err := os.CreateTemp(t.TempDir(), "*.txt")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = src.WriteString("body")
	_ = src.Close()

	// Point outputDir under an existing regular file so MkdirAll fails.
	blocker := filepath.Join(t.TempDir(), "afile")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(blocker, "sub")
	if _, err := preprocess.ExtractToFile(context.Background(), src.Name(), outDir); err == nil {
		t.Error("want error when output dir cannot be created")
	}
}

// ── helpers ───────────────────────────────────────────────────────────────────

func mustExtract(t *testing.T, mime, content string) string {
	t.Helper()
	ex, err := preprocess.NewExtractor(mime)
	if err != nil {
		t.Fatalf("NewExtractor(%q): %v", mime, err)
	}
	out, err := ex.Extract(context.Background(), strings.NewReader(content))
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	return out
}

// @openspec text-extraction#saving
//
// The cache name carries the extractor version, so improving an extractor stops
// the old text from being reused for content that has not changed.
func TestCacheName_carriesTheExtractorVersion(t *testing.T) {
	name := preprocess.CacheName("abc123")
	if !strings.HasPrefix(name, "abc123.") || !strings.HasSuffix(name, ".txt") {
		t.Fatalf("CacheName = %q, want abc123.<version>.txt", name)
	}
	if !strings.Contains(name, fmt.Sprintf("v%d", preprocess.ExtractorVersion)) {
		t.Errorf("CacheName = %q, want it to name version %d", name, preprocess.ExtractorVersion)
	}
	if name == "abc123.txt" {
		t.Error("CacheName must differ from the unversioned name it replaces")
	}
}

// @openspec text-extraction#older-text
//
// Text cached by an earlier version is still findable: it is worse than
// re-extracting, but better than a document that cannot be read at all.
func TestOlderCacheNames_includesTheUnversionedName(t *testing.T) {
	older := preprocess.OlderCacheNames("abc123")
	if len(older) == 0 {
		t.Fatal("OlderCacheNames returned none")
	}
	var hasUnversioned bool
	for _, n := range older {
		if n == "abc123.txt" {
			hasUnversioned = true
		}
		if n == preprocess.CacheName("abc123") {
			t.Errorf("OlderCacheNames should not include the current name %q", n)
		}
	}
	if !hasUnversioned {
		t.Errorf("OlderCacheNames = %v, want the pre-versioning name abc123.txt", older)
	}
}

// @openspec text-extraction#saving
func TestExtractToFile_writesTheVersionedName(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(src, []byte("# hi"), 0o600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "extracted")

	got, err := preprocess.ExtractToFile(context.Background(), src, out)
	if err != nil {
		t.Fatalf("ExtractToFile: %v", err)
	}
	sha, err := preprocess.HashFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(out, preprocess.CacheName(sha)); got != want {
		t.Errorf("wrote %q, want %q", got, want)
	}
}
