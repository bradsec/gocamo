package generator

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"math/rand/v2"

	"github.com/bradsec/gocamo/internal/utils"
	"github.com/bradsec/gocamo/pkg/config"
)

// ImageGenerator creates camouflage patterns by analyzing input images to extract dominant colors.
// Its own output is a simplified version of the photo. With Config.Style set, the photo's colors are
// drawn by one of the palette generators instead.
type ImageGenerator struct {
	InputFile string
}

// Generate creates a camouflage pattern by analyzing an input image to extract dominant colors using k-means clustering.
// The returned palette lists the colors the pattern was built from.
func (ig *ImageGenerator) Generate(ctx context.Context, cfg *config.Config, _ []color.RGBA) (image.Image, []color.RGBA, error) {
	// Use the centralized pixel size adjustment for perfect fit
	adjustedBasePixelSize := cfg.AdjustBasePixelSize()

	inputImg, err := utils.LoadImage(ig.InputFile)
	if err != nil {
		return nil, nil, fmt.Errorf("error loading image: %w", err)
	}
	thumbnail := averageThumbnail(inputImg, cfg.Width, cfg.Height)
	mainColors, err := extractColors(ctx, thumbnail, cfg.KValue)
	if err != nil {
		return nil, nil, fmt.Errorf("error extracting colors from image: %w", err)
	}
	if cfg.Style != "" {
		img, err := generateStyled(ctx, cfg, thumbnail, mainColors)
		return img, mainColors, err
	}

	resized := resizeAndCropImage(inputImg, cfg.Width, cfg.Height)
	enhanced := laplacianFilter(averagePooling(resized, adjustedBasePixelSize))

	result := image.NewRGBA(image.Rect(0, 0, cfg.Width, cfg.Height))
	bounds := enhanced.Bounds()
	for y := range bounds.Dy() {
		if err := ctxErr(ctx); err != nil {
			return nil, nil, err
		}
		for x := range bounds.Dx() {
			block := image.Rect(x, y, x+1, y+1)
			block.Min = block.Min.Mul(adjustedBasePixelSize)
			block.Max = block.Max.Mul(adjustedBasePixelSize)
			closest := closestColor(enhanced.At(x, y), mainColors)
			draw.Draw(result, block, image.NewUniform(closest), image.Point{}, draw.Src)
		}
	}

	if cfg.AddNoise {
		addNoiseRGBA(result, mainColors)
	}

	if cfg.AddEdge {
		addEdgeDetailsRGBA(result, adjustedBasePixelSize)
	}
	if err := applyMaterialEffects(ctx, result.Pix, cfg.Width, cfg.Height, cfg, mainColors, adjustedBasePixelSize); err != nil {
		return nil, nil, err
	}
	return result, mainColors, nil
}

func averagePooling(img image.Image, poolSize int) image.Image {
	bounds := img.Bounds()
	width := (bounds.Dx() + poolSize - 1) / poolSize
	height := (bounds.Dy() + poolSize - 1) / poolSize

	result := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			corner := bounds.Min.Add(image.Pt(x*poolSize, y*poolSize))
			block := image.Rectangle{Min: corner, Max: corner.Add(image.Pt(poolSize, poolSize))}
			result.SetRGBA(x, y, averageColor(img, block.Intersect(bounds)))
		}
	}
	return result
}

func laplacianFilter(img image.Image) image.Image {
	bounds := img.Bounds()

	result := image.NewRGBA(bounds)

	// Gentler edge detection kernel to reduce harsh borders
	kernel := [][]float64{
		{0, -0.25, 0},
		{-0.25, 2, -0.25},
		{0, -0.25, 0},
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var sumR, sumG, sumB float64

			for ky := -1; ky <= 1; ky++ {
				for kx := -1; kx <= 1; kx++ {
					nx, ny := x+kx, y+ky
					if image.Pt(nx, ny).In(bounds) {
						r, g, b, _ := img.At(nx, ny).RGBA()
						k := kernel[ky+1][kx+1]
						sumR += float64(r>>8) * k
						sumG += float64(g>>8) * k
						sumB += float64(b>>8) * k
					}
				}
			}

			// Reduce the edge enhancement effect and blend with original
			r, g, b, _ := img.At(x, y).RGBA()
			origR, origG, origB := float64(r>>8), float64(g>>8), float64(b>>8)

			// Mix 70% original + 30% edge-enhanced for subtle effect
			mixR := origR*0.7 + (origR+sumR*0.3)*0.3
			mixG := origG*0.7 + (origG+sumG*0.3)*0.3
			mixB := origB*0.7 + (origB+sumB*0.3)*0.3

			result.Set(x, y, color.RGBA{
				R: uint8(min(255, max(0, mixR))),
				G: uint8(min(255, max(0, mixG))),
				B: uint8(min(255, max(0, mixB))),
				A: 255,
			})
		}
	}

	return result
}

func kMeansClustering(ctx context.Context, pixels []color.Color, k int, maxIterations int) ([]color.RGBA, error) {
	if k <= 0 {
		return nil, fmt.Errorf("k-means requires at least one cluster, got k=%d", k)
	}

	if len(pixels) == 0 {
		return nil, fmt.Errorf("k-means requires at least one pixel")
	}

	// OKLab distances match how different two colors look to the eye.
	points := make([][3]float64, len(pixels))
	for i, p := range pixels {
		points[i] = toOKLab(color.RGBAModel.Convert(p).(color.RGBA))
	}
	seeds := spreadSeeds(points, k)
	centroids := append([][3]float64(nil), seeds...)
	assignments := make([]int, len(points))
	sums := make([][3]float64, len(centroids))
	counts := make([]int, len(centroids))
	for iteration := range maxIterations {
		if err := ctxErr(ctx); err != nil {
			return nil, err
		}
		clear(sums)
		clear(counts)
		changed := iteration == 0
		for i, point := range points {
			if i%65536 == 0 {
				if err := ctxErr(ctx); err != nil {
					return nil, err
				}
			}
			closest := 0
			best := distance(point, centroids[0])
			for j := 1; j < len(centroids); j++ {
				if d := distance(point, centroids[j]); d < best {
					closest, best = j, d
				}
			}
			if assignments[i] != closest {
				assignments[i] = closest
				changed = true
			}
			counts[closest]++
			for channel, value := range point {
				sums[closest][channel] += value
			}
		}
		if !changed {
			break
		}
		for i, count := range counts {
			if count > 0 {
				for channel, sum := range sums[i] {
					centroids[i][channel] = sum / float64(count)
				}
			}
		}
		for i, count := range counts {
			if count != 0 {
				continue
			}
			// Include earlier replacements when finding the next furthest point.
			farthest := -1.0
			for _, point := range points {
				nearest := math.Inf(1)
				for j, c := range centroids {
					if counts[j] > 0 || j < i {
						nearest = min(nearest, distance(point, c))
					}
				}
				if nearest > farthest {
					centroids[i], farthest = point, nearest
				}
			}
		}
	}

	// Distinct means can quantize to the same RGB value.
	result := make([]color.RGBA, 0, k)
	used := make(map[color.RGBA]bool, k)
	for _, c := range append(centroids, seeds...) {
		rgb := fromOKLab(c)
		if !used[rgb] {
			used[rgb] = true
			result = append(result, rgb)
			if len(result) == k {
				break
			}
		}
	}
	for len(result) < k {
		result = append(result, result[0])
	}
	return result, nil
}

// spreadSeeds picks up to k distinct starting points, favouring points far from
// those already picked (k-means++), so small but distinct colors get a cluster.
// The random source is fixed so a photo always yields the same palette.
func spreadSeeds(points [][3]float64, k int) [][3]float64 {
	rng := rand.New(rand.NewPCG(1, 2))
	seeds := [][3]float64{points[rng.IntN(len(points))]}
	nearest := make([]float64, len(points))
	for i := range nearest {
		nearest[i] = math.Inf(1)
	}
	for len(seeds) < k {
		total := 0.0
		for i, point := range points {
			d := distance(point, seeds[len(seeds)-1])
			nearest[i] = min(nearest[i], d*d)
			total += nearest[i]
		}
		if total == 0 {
			break // every distinct color is already a seed
		}
		pick, target := -1, rng.Float64()*total
		for i, weight := range nearest {
			if weight == 0 {
				continue
			}
			pick = i
			if target -= weight; target < 0 {
				break
			}
		}
		seeds = append(seeds, points[pick])
	}
	return seeds
}

func distance(a, b [3]float64) float64 {
	return math.Sqrt((a[0]-b[0])*(a[0]-b[0]) + (a[1]-b[1])*(a[1]-b[1]) + (a[2]-b[2])*(a[2]-b[2]))
}

func closestColor(c color.Color, candidates []color.RGBA) color.RGBA {
	closest, best := candidates[0], math.Inf(1)
	for _, candidate := range candidates {
		if d := colorDistance(c, candidate); d < best {
			closest, best = candidate, d
		}
	}
	return closest
}

func colorDistance(c1, c2 color.Color) float64 {
	r1, g1, b1, _ := c1.RGBA()
	r2, g2, b2, _ := c2.RGBA()
	return math.Sqrt(math.Pow(float64(r1>>8)-float64(r2>>8), 2) +
		math.Pow(float64(g1>>8)-float64(g2>>8), 2) +
		math.Pow(float64(b1>>8)-float64(b2>>8), 2))
}

// BilinearScale performs bilinear interpolation to resize an image to the specified dimensions.
// It uses bilinear interpolation to calculate pixel values by considering the four nearest
// pixels in the source image and computing a weighted average based on the fractional
// position. This provides smooth scaling with better quality than nearest-neighbor interpolation.
//
// The function maps each pixel in the destination image to a corresponding position in the
// source image, then interpolates the color values from the surrounding pixels to create
// a smooth transition.
//
// Parameters:
//   - src: The source image to be resized
//   - dstWidth: Target width for the resized image
//   - dstHeight: Target height for the resized image
//
// Returns a new RGBA image with the specified dimensions containing the interpolated pixel data.
func BilinearScale(src image.Image, dstWidth, dstHeight int) *image.RGBA {
	return bilinearScale(src, src.Bounds(), dstWidth, dstHeight)
}

func bilinearScale(src image.Image, srcBounds image.Rectangle, dstWidth, dstHeight int) *image.RGBA {
	srcWidth := srcBounds.Dx()
	srcHeight := srcBounds.Dy()

	dst := image.NewRGBA(image.Rect(0, 0, dstWidth, dstHeight))

	for dy := 0; dy < dstHeight; dy++ {
		for dx := 0; dx < dstWidth; dx++ {
			// Calculate the corresponding position in the source image
			sx := (float64(dx) / float64(dstWidth)) * float64(srcWidth)
			sy := (float64(dy) / float64(dstHeight)) * float64(srcHeight)

			// Determine the four nearest pixels
			x0 := int(math.Floor(sx))
			y0 := int(math.Floor(sy))
			x1 := int(math.Ceil(sx))
			y1 := int(math.Ceil(sy))

			// Clamp coordinates to ensure they are within bounds
			if x1 >= srcWidth {
				x1 = srcWidth - 1
			}
			if y1 >= srcHeight {
				y1 = srcHeight - 1
			}

			// Calculate interpolation weights
			tx := sx - float64(x0)
			ty := sy - float64(y0)

			// Get the colors of the four surrounding pixels
			c00 := src.At(srcBounds.Min.X+x0, srcBounds.Min.Y+y0)
			c01 := src.At(srcBounds.Min.X+x0, srcBounds.Min.Y+y1)
			c10 := src.At(srcBounds.Min.X+x1, srcBounds.Min.Y+y0)
			c11 := src.At(srcBounds.Min.X+x1, srcBounds.Min.Y+y1)

			// Compute the interpolated color
			r00, g00, b00, a00 := c00.RGBA()
			r01, g01, b01, a01 := c01.RGBA()
			r10, g10, b10, a10 := c10.RGBA()
			r11, g11, b11, a11 := c11.RGBA()

			r := uint8((float64(r00)*(1-tx)*(1-ty) +
				float64(r01)*(1-tx)*ty +
				float64(r10)*tx*(1-ty) +
				float64(r11)*tx*ty) / 256)
			g := uint8((float64(g00)*(1-tx)*(1-ty) +
				float64(g01)*(1-tx)*ty +
				float64(g10)*tx*(1-ty) +
				float64(g11)*tx*ty) / 256)
			b := uint8((float64(b00)*(1-tx)*(1-ty) +
				float64(b01)*(1-tx)*ty +
				float64(b10)*tx*(1-ty) +
				float64(b11)*tx*ty) / 256)
			a := uint8((float64(a00)*(1-tx)*(1-ty) +
				float64(a01)*(1-tx)*ty +
				float64(a10)*tx*(1-ty) +
				float64(a11)*tx*ty) / 256)

			dst.Set(dx, dy, color.RGBA{R: r, G: g, B: b, A: a})
		}
	}

	return dst
}

// cropToAspect returns the largest centred rectangle with the target's aspect
// ratio, at least one pixel on each side.
func cropToAspect(bounds image.Rectangle, targetWidth, targetHeight int) image.Rectangle {
	w, h := bounds.Dx(), bounds.Dy()
	cropWidth := max(1, min(w, h*targetWidth/targetHeight))
	cropHeight := max(1, min(h, w*targetHeight/targetWidth))
	origin := bounds.Min.Add(image.Pt((w-cropWidth)/2, (h-cropHeight)/2))
	return image.Rectangle{Min: origin, Max: origin.Add(image.Pt(cropWidth, cropHeight))}
}

// Crop before scaling so extreme source aspect ratios cannot inflate the intermediate.
func resizeAndCropImage(img image.Image, targetWidth, targetHeight int) image.Image {
	const smallestSide = 256
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 || targetWidth <= 0 || targetHeight <= 0 {
		return image.NewRGBA(image.Rect(0, 0, targetWidth, targetHeight))
	}
	crop := cropToAspect(bounds, targetWidth, targetHeight)

	// Keep the smoothing pass bounded even for narrow targets.
	short := min(targetWidth, targetHeight)
	width := min(max(targetWidth, smallestSide), targetWidth*smallestSide/short)
	height := min(max(targetHeight, smallestSide), targetHeight*smallestSide/short)
	smoothed := bilinearScale(img, crop, width, height)
	return BilinearScale(smoothed, targetWidth, targetHeight)
}
