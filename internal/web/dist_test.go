package web

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// sourceHash fingerprints the page's source the way web/fingerprint.js does:
// every file under web/ except node_modules, by path in byte order, with
// line endings as LF.
func sourceHash(t *testing.T, root string) string {
	t.Helper()
	var paths []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "node_modules" {
			return filepath.SkipDir
		}
		if !d.IsDir() {
			rel, _ := filepath.Rel(root, p)
			paths = append(paths, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(paths)
	h := sha256.New()
	for _, p := range paths {
		b, err := os.ReadFile(filepath.Join(root, p))
		if err != nil {
			t.Fatal(err)
		}
		h.Write([]byte(p + "\x00"))
		h.Write(bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")))
		h.Write([]byte("\x00"))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// TestBuiltPageMatchesItsSource fails when web/ has changed since the page
// in dist/ was built, so the committed page can never fall behind.
func TestBuiltPageMatchesItsSource(t *testing.T) {
	built, err := fs.ReadFile(dist, "dist/source.sha256")
	if err != nil {
		t.Fatalf("dist has no fingerprint: %v", err)
	}
	if got := sourceHash(t, "../../web"); got != strings.TrimSpace(string(built)) {
		t.Fatal("the built page in internal/web/dist is behind web/: run `npm ci` and `npm run build` in web/")
	}
}
