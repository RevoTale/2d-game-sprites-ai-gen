package generate

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/RevoTale/2d-game-sprites-ai-gen/internal/provider"
)

// An orphan may be a paid result saved just before a crash. Never overwrite
// it or silently adopt bytes that the manifest cannot authenticate.
func prepareRawPath(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	path := filepath.Join(dir, "raw-candidate.png")
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	return fmt.Errorf("unrecorded raw candidate at %q; inspect the interrupted run before requesting a new draft", path)
}

// Persist the provider response before any fallible local processing. A zero
// quality version means the normal reprocessing path still has work to do.
func saveRawCandidate(opts Options, manifest *Manifest, attempt *Attempt, dir string, result provider.Result) error {
	c := Candidate{ID: "01", RawPath: filepath.Join(dir, "raw-candidate.png"),
		RawSHA256:      fmt.Sprintf("%x", sha256.Sum256(result.PNG)),
		NormalizedPath: filepath.Join(dir, "normalized.png"), MetricsPath: filepath.Join(dir, "metrics.json"), Metadata: result.Metadata}
	if err := writeSyncedFile(c.RawPath, result.PNG); err != nil {
		return err
	}
	attempt.Candidates = append(attempt.Candidates, c)
	return Save(opts.OutputDir, opts.RunID, manifest)
}

func verifyRawCandidate(c Candidate) error {
	if c.RawSHA256 == "" {
		return nil
	} // Existing V12 manifests predate response digests.
	digest, err := fileSHA256(c.RawPath)
	if err != nil {
		return fmt.Errorf("read raw candidate: %w", err)
	}
	if digest != c.RawSHA256 {
		return fmt.Errorf("raw candidate checksum mismatch at %q", c.RawPath)
	}
	return nil
}
