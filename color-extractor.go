package colorextractor

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"math/rand"
	"sort"
)

type RGB struct {
	R, G, B uint8
}

type ColorCluster struct {
	Color RGB
	Count int
}

// ExtractDominantColors extracts dominant colors from an image reader
func ExtractDominantColors(reader io.Reader) ([]string, error) {
	img, _, err := image.Decode(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %v", err)
	}

	bounds := img.Bounds()
	maxSize := 200
	scale := float64(maxSize) / float64(bounds.Dx())
	if scale > 1 {
		scale = 1
	}

	newWidth := int(float64(bounds.Dx()) * scale)
	newHeight := int(float64(bounds.Dy()) * scale)

	if newWidth < 1 {
		newWidth = 1
	}
	if newHeight < 1 {
		newHeight = 1
	}

	resizedImg := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))
	for y := 0; y < newHeight; y++ {
		for x := 0; x < newWidth; x++ {
			srcX := int(float64(x) * float64(bounds.Dx()) / float64(newWidth))
			srcY := int(float64(y) * float64(bounds.Dy()) / float64(newHeight))
			resizedImg.Set(x, y, img.At(srcX, srcY))
		}
	}

	colors := extractColors(resizedImg, newWidth, newHeight)

	if len(colors) == 0 {
		return []string{"", ""}, nil
	}

	clusters := kMeansColors(colors, 5)

	sort.Slice(clusters, func(i, j int) bool {
		return clusters[i].Count > clusters[j].Count
	})

	var result []string
	if len(clusters) > 0 {
		result = append(result, rgbToHex(clusters[0].Color))
	} else {
		result = append(result, "")
	}

	if len(clusters) > 1 {
		result = append(result, rgbToHex(clusters[1].Color))
	} else {
		result = append(result, "")
	}

	return result, nil
}

func extractColors(img image.Image, width, height int) []RGB {
	var colors []RGB
	sampleRate := 4

	for y := 0; y < height; y += sampleRate {
		for x := 0; x < width; x += sampleRate {
			r, g, b, a := img.At(x, y).RGBA()

			r8 := toUint8(r)
			g8 := toUint8(g)
			b8 := toUint8(b)
			a8 := toUint8(a)

			if a8 > 128 && int(r8+g8+b8) > 50 && int(r8+g8+b8) < 255*3 {
				colors = append(colors, RGB{R: r8, G: g8, B: b8})
			}
		}
	}
	return colors
}

func kMeansColors(colors []RGB, k int) []ColorCluster {
	if len(colors) == 0 {
		return nil
	}

	// Initialize centroids randomly but reproducibly
	centroids := make([]RGB, k)
	for i := 0; i < k; i++ {
		// #nosec
		randomIndex := rand.Intn(len(colors))
		centroids[i] = colors[randomIndex]
	}

	for iteration := 0; iteration < 10; iteration++ {
		clusters := make([][]RGB, k)
		for _, color := range colors {
			minDistance := math.MaxFloat64
			bestCluster := 0
			for idx, centroid := range centroids {
				distance := colorDistance(color, centroid)
				if distance < minDistance {
					minDistance = distance
					bestCluster = idx
				}
			}
			clusters[bestCluster] = append(clusters[bestCluster], color)
		}

		// Update centroids
		for idx, cluster := range clusters {
			if len(cluster) > 0 {
				var sumR, sumG, sumB int
				for _, c := range cluster {
					sumR += int(c.R)
					sumG += int(c.G)
					sumB += int(c.B)
				}
				centroids[idx] = RGB{
					R: clampToUint8(sumR / len(cluster)),
					G: clampToUint8(sumG / len(cluster)),
					B: clampToUint8(sumB / len(cluster)),
				}
			}
		}
	}

	// Convert to clusters with counts
	var finalClusters []ColorCluster
	for idx, centroid := range centroids {
		count := 0
		for _, color := range colors {
			minDistance := math.MaxFloat64
			bestCentroid := 0
			for i, c := range centroids {
				distance := colorDistance(color, c)
				if distance < minDistance {
					minDistance = distance
					bestCentroid = i
				}
			}
			if bestCentroid == idx {
				count++
			}
		}
		if count > 0 {
			finalClusters = append(finalClusters, ColorCluster{Color: centroid, Count: count})
		}
	}
	return finalClusters
}

func colorDistance(c1, c2 RGB) float64 {
	dr := float64(c1.R) - float64(c2.R)
	dg := float64(c1.G) - float64(c2.G)
	db := float64(c1.B) - float64(c2.B)
	return math.Sqrt(dr*dr + dg*dg + db*db)
}

func rgbToHex(rgb RGB) string {
	return fmt.Sprintf("#%02X%02X%02X", rgb.R, rgb.G, rgb.B)
}

// toUint8 safely converts a uint32 from color.Color.RGBA()
// into uint8 by shifting and clamping into [0,255].
func toUint8(v uint32) uint8 {
	// #nosec
	return uint8((v >> 8) & 0xFF)
}

func clampToUint8(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}
