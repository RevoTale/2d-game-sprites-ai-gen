package output_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RevoTale/2d-game-sprites-ai-gen/internal/output"
	"github.com/stretchr/testify/require"
)

func TestValidateIgnoresOnlyRegularFinderMetadata(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	for _, relative := range []string{
		".DS_Store", "runs/.DS_Store", "runs/v12/.DS_Store",
		"runs/v12/targets/knight/review/.DS_Store", "runs/v12/manifest.json",
	} {
		writeOutputFixture(t, root, relative)
	}

	require.NoError(t, output.Validate(root))
}

func TestValidateFinderMetadataDoesNotHideUnexpectedFiles(t *testing.T) {
	t.Parallel()

	for _, relative := range []string{
		"catalog/app.js", "runs/run/targets/knight/notes.txt", "runs/run/stray.png",
		".DS_Store.png", ".DS_Store.bak", ".ds_store", ".Ds_Store", ".DS_Store/hidden.png",
	} {
		t.Run(relative, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			// Case-only siblings alias on insensitive filesystems; keep the intended rejected basename intact.
			if filepath.Dir(relative) != ".DS_Store" && !strings.EqualFold(relative, ".DS_Store") {
				writeOutputFixture(t, root, ".DS_Store")
			}
			writeOutputFixture(t, root, relative)
			requireFinderCaseFixture(t, root, relative)

			err := output.Validate(root)
			require.ErrorContains(t, err, relative)
		})
	}
}

func requireFinderCaseFixture(t *testing.T, root, relative string) {
	t.Helper()
	if !strings.EqualFold(relative, ".DS_Store") {
		return
	}

	entries, err := os.ReadDir(root)
	require.NoError(t, err)
	require.Len(t, entries, 1, "a case-only fixture must not overwrite an accepted metadata sibling")
	require.Equal(t, relative, entries[0].Name(), "the validator must actually encounter the rejected spelling")
}

func TestValidateRejectsFinderNamedSymlink(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	target := filepath.Join(t.TempDir(), "outside.png")
	require.NoError(t, os.WriteFile(target, []byte("fixture"), 0o644))
	require.NoError(t, os.Symlink(target, filepath.Join(root, ".DS_Store")))

	err := output.Validate(root)
	require.ErrorContains(t, err, ".DS_Store")
}

func writeOutputFixture(t *testing.T, root, relative string) {
	t.Helper()

	path := filepath.Join(root, filepath.FromSlash(relative))
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte("fixture"), 0o644))
}
