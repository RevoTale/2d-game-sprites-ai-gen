package generate

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
)

// These are observations, not acceptance thresholds. Held poses can be
// intentional and action extents must never drive per-frame rescaling.
type continuityRow struct {
	TargetID      string          `json:"targetId"`
	Canvas        image.Point     `json:"canvas"`
	Bounds        image.Rectangle `json:"visibleBounds"`
	VisiblePixels int             `json:"visiblePixels"`
	Colors        int             `json:"colors"`
	DuplicateOf   string          `json:"duplicateOf,omitempty"`
}

type visualKey struct {
	size   image.Point
	pixels [sha256.Size]byte
}

func writeContinuity(dir string, manifest *Manifest, ids []string) error {
	rows := make([]continuityRow, 0, len(ids))
	seen := make(map[visualKey]string)
	for _, id := range ids {
		target := manifest.Targets[id]
		if target == nil {
			return fmt.Errorf("missing review target %q", id)
		}
		row, key, err := measureTarget(target.NormalizedPath)
		if err != nil {
			return fmt.Errorf("inspect %q: %w", id, err)
		}
		row.TargetID = id
		row.DuplicateOf = seen[key]
		if row.DuplicateOf == "" {
			seen[key] = id
		}
		rows = append(rows, row)
	}
	data, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		return err
	}
	return writeJSONData(filepath.Join(dir, "review", "continuity.json"), data)
}

func measureTarget(path string) (continuityRow, visualKey, error) {
	f, err := os.Open(path)
	if err != nil {
		return continuityRow{}, visualKey{}, err
	}
	defer f.Close()
	src, err := png.Decode(f)
	if err != nil {
		return continuityRow{}, visualKey{}, err
	}
	row, key := measureContinuity(src)
	return row, key, nil
}

func measureContinuity(src image.Image) (continuityRow, visualKey) {
	// Normalize to premultiplied pixels to ignore hidden RGB and PNG encoding.
	pixels := image.NewRGBA(src.Bounds())
	draw.Draw(pixels, pixels.Bounds(), src, src.Bounds().Min, draw.Src)
	row := continuityRow{Canvas: pixels.Bounds().Size()}
	colors := make(map[color.RGBA]struct{})
	for y := pixels.Rect.Min.Y; y < pixels.Rect.Max.Y; y++ {
		for x := pixels.Rect.Min.X; x < pixels.Rect.Max.X; x++ {
			c := pixels.RGBAAt(x, y)
			if c.A == 0 {
				continue
			}
			colors[c] = struct{}{}
			row.VisiblePixels++
			row.Bounds = row.Bounds.Union(image.Rect(x, y, x+1, y+1))
		}
	}
	row.Colors = len(colors)
	return row, visualKey{size: row.Canvas, pixels: sha256.Sum256(pixels.Pix)}
}
