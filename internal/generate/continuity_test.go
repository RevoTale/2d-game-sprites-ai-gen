package generate

import (
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestContinuityVisiblePixels(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 6, 4))
	src.SetNRGBA(2, 1, color.NRGBA{R: 55, A: 255})
	src.SetNRGBA(4, 2, color.NRGBA{B: 88, A: 255})
	row, key := measureContinuity(src)
	require.Equal(t, image.Rect(2, 1, 5, 3), row.Bounds)
	require.Equal(t, 2, row.VisiblePixels)
	require.Equal(t, 2, row.Colors)
	src.SetNRGBA(0, 0, color.NRGBA{G: 70})
	_, hidden := measureContinuity(src)
	require.Equal(t, key, hidden)
	src.SetNRGBA(0, 0, color.NRGBA{G: 70, A: 255})
	_, visible := measureContinuity(src)
	require.NotEqual(t, key, visible)
}
