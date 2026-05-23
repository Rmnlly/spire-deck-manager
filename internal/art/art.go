// Package art renders PNG images as truecolor half-block ANSI strings for the
// terminal. Each character cell encodes two vertical pixels: the upper half
// block (▀) is drawn in the top pixel's color with the bottom pixel as the
// background, doubling vertical resolution.
package art

import (
	"fmt"
	"image"
	_ "image/png"
	"os"
	"strings"
)

// alphaThreshold below which a pixel is treated as transparent (shows the
// terminal background instead of a color).
const alphaThreshold = 0x4000 // out of 0xffff

// RenderFile loads a PNG and renders it as ANSI half-block art `cols` cells
// wide. Height is derived from the image's aspect ratio.
func RenderFile(path string, cols int) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return "", err
	}
	return Render(img, cols), nil
}

// Render converts an image to ANSI half-block art `cols` cells wide.
func Render(img image.Image, cols int) string {
	if cols < 1 {
		cols = 1
	}
	b := img.Bounds()
	srcW, srcH := b.Dx(), b.Dy()
	if srcW == 0 || srcH == 0 {
		return ""
	}

	outW := cols
	// Each cell is 1 source-pixel wide and 2 tall, which is ~square on screen,
	// so no extra aspect correction is needed beyond the /2 for rows.
	outH := int(float64(outW) * float64(srcH) / float64(srcW))
	if outH < 2 {
		outH = 2
	}
	if outH%2 != 0 {
		outH++ // even, so every cell has a top and bottom pixel
	}
	rows := outH / 2

	var sb strings.Builder
	for row := 0; row < rows; row++ {
		for col := 0; col < outW; col++ {
			topR, topG, topB, topA := sample(img, b, srcW, srcH, outW, outH, col, row*2)
			botR, botG, botB, botA := sample(img, b, srcW, srcH, outW, outH, col, row*2+1)

			topOn := topA >= alphaThreshold
			botOn := botA >= alphaThreshold

			switch {
			case topOn && botOn:
				fmt.Fprintf(&sb, "\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm▀", topR, topG, topB, botR, botG, botB)
			case topOn && !botOn:
				fmt.Fprintf(&sb, "\x1b[0m\x1b[38;2;%d;%d;%dm▀", topR, topG, topB)
			case !topOn && botOn:
				fmt.Fprintf(&sb, "\x1b[0m\x1b[38;2;%d;%d;%dm▄", botR, botG, botB)
			default:
				sb.WriteString("\x1b[0m ")
			}
		}
		sb.WriteString("\x1b[0m\n")
	}
	return strings.TrimRight(sb.String(), "\n")
}

// sample returns the nearest-neighbor pixel (0-255 channels) for output cell
// (ox, oy) mapped back into the source image.
func sample(img image.Image, b image.Rectangle, srcW, srcH, outW, outH, ox, oy int) (r, g, bl, a int) {
	sx := b.Min.X + ox*srcW/outW
	sy := b.Min.Y + oy*srcH/outH
	cr, cg, cb, ca := img.At(sx, sy).RGBA() // 16-bit per channel
	return int(cr >> 8), int(cg >> 8), int(cb >> 8), int(ca)
}
