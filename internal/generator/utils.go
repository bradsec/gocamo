package generator

import (
	"context"
	"image"
	"image/color"
	"math/rand/v2"
)

// ctxErr reports the context error without blocking, allowing long-running
// generation loops to honor cancellation and worker timeouts.
func ctxErr(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}

func addNoiseRGBA(img *image.RGBA, colors []color.RGBA) {
	if img == nil || len(colors) == 0 {
		return
	}
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if rand.Float32() < 0.05 { // 5% chance to add noise
				noiseColor := colors[rand.IntN(len(colors))]
				currentColor := img.RGBAAt(x, y)

				// Blend the current color with the noise color
				r := uint8((int(currentColor.R) + int(noiseColor.R)) / 2)
				g := uint8((int(currentColor.G) + int(noiseColor.G)) / 2)
				b := uint8((int(currentColor.B) + int(noiseColor.B)) / 2)

				img.Set(x, y, color.RGBA{r, g, b, 255})
			}
		}
	}
}

func addNoiseNRGBA(img *image.NRGBA, colors []color.RGBA) {
	if img == nil || len(colors) == 0 {
		return
	}
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if rand.Float32() < 0.05 { // 5% chance to add noise
				noiseColor := colors[rand.IntN(len(colors))]
				currentColor := img.NRGBAAt(x, y)

				// Blend the current color with the noise color
				r := uint8((int(currentColor.R) + int(noiseColor.R)) / 2)
				g := uint8((int(currentColor.G) + int(noiseColor.G)) / 2)
				b := uint8((int(currentColor.B) + int(noiseColor.B)) / 2)

				img.Set(x, y, color.RGBA{r, g, b, 255})
			}
		}
	}
}

func addEdgeDetailsRGBA(img *image.RGBA, basePixelSize int) {
	if img == nil || basePixelSize <= 0 {
		return
	}
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			// Check if we're near edge boundaries (within 2 pixels)
			nearEdgeX := (x%basePixelSize) <= 1 || (x%basePixelSize) >= (basePixelSize-2)
			nearEdgeY := (y%basePixelSize) <= 1 || (y%basePixelSize) >= (basePixelSize-2)

			if nearEdgeX || nearEdgeY {
				if rand.Float32() < 0.2 { // Reduced from 40% to 20% for subtlety
					currentColor := img.RGBAAt(x, y)

					// Much gentler variation - only ±8 instead of ±20
					variation := rand.IntN(17) - 8 // -8 to +8

					// Apply variation more subtly based on distance from edge
					edgeDistX := min(x%basePixelSize, basePixelSize-(x%basePixelSize))
					edgeDistY := min(y%basePixelSize, basePixelSize-(y%basePixelSize))
					edgeDist := min(edgeDistX, edgeDistY)

					// Fade the effect as we move away from edges
					fadeStrength := 1.0 - float64(edgeDist)/2.0
					if fadeStrength < 0 {
						fadeStrength = 0
					}

					adjustedVariation := int(float64(variation) * fadeStrength)

					r := uint8(clamp(int(currentColor.R)+adjustedVariation, 0, 255))
					g := uint8(clamp(int(currentColor.G)+adjustedVariation, 0, 255))
					b := uint8(clamp(int(currentColor.B)+adjustedVariation, 0, 255))
					img.Set(x, y, color.RGBA{r, g, b, 255})
				}
			}
		}
	}
}

func addEdgeDetailsNRGBA(img *image.NRGBA, basePixelSize int) {
	if img == nil || basePixelSize <= 0 {
		return
	}
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if x%basePixelSize == 0 || y%basePixelSize == 0 {
				if rand.Float32() < 0.4 { // 40% chance for edge details
					currentColor := img.NRGBAAt(x, y)
					r := uint8(clamp(int(currentColor.R)+rand.IntN(41)-20, 0, 255))
					g := uint8(clamp(int(currentColor.G)+rand.IntN(41)-20, 0, 255))
					b := uint8(clamp(int(currentColor.B)+rand.IntN(41)-20, 0, 255))
					img.Set(x, y, color.RGBA{r, g, b, 255})
				}
			}
		}
	}
}

func clamp(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
