package colorextractor

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"reflect"
	"strings"
	"testing"
)

// createTestImage creates a simple test image with specified colors
func createTestImage(width, height int, colors []color.RGBA) (io.Reader, error) {
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// Fill image with colors in blocks
	blockWidth := width / len(colors)
	for i, c := range colors {
		startX := i * blockWidth
		endX := startX + blockWidth
		if i == len(colors)-1 {
			endX = width // Ensure we fill the entire width
		}

		for y := 0; y < height; y++ {
			for x := startX; x < endX; x++ {
				img.Set(x, y, c)
			}
		}
	}

	var buf bytes.Buffer
	err := png.Encode(&buf, img)
	return &buf, err
}

// createSolidColorImage creates an image with a single solid color
func createSolidColorImage(width, height int, c color.RGBA) (io.Reader, error) {
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, c)
		}
	}

	var buf bytes.Buffer
	err := png.Encode(&buf, img)
	return &buf, err
}

func TestExtractDominantColors(t *testing.T) {
	tests := []struct {
		name        string
		imageColors []color.RGBA
		width       int
		height      int
		expectError bool
		validate    func(t *testing.T, result []string)
	}{
		{
			name: "single red color",
			imageColors: []color.RGBA{
				{R: 255, G: 0, B: 0, A: 255},
			},
			width:       100,
			height:      100,
			expectError: false,
			validate: func(t *testing.T, result []string) {
				if len(result) != 2 {
					t.Errorf("Expected 2 colors, got %d", len(result))
				}
				// Should contain red color
				if !strings.Contains(result[0], "FF") && !strings.Contains(result[1], "FF") {
					t.Errorf("Expected red color in result, got %v", result)
				}
			},
		},
		{
			name: "multiple colors",
			imageColors: []color.RGBA{
				{R: 255, G: 0, B: 0, A: 255}, // Red
				{R: 0, G: 255, B: 0, A: 255}, // Green
				{R: 0, G: 0, B: 255, A: 255}, // Blue
			},
			width:       150,
			height:      100,
			expectError: false,
			validate: func(t *testing.T, result []string) {
				if len(result) != 2 {
					t.Errorf("Expected 2 colors, got %d", len(result))
				}
				// Should return non-empty hex colors
				for i, color := range result {
					if color == "" {
						continue // Empty is allowed for second color
					}
					if !strings.HasPrefix(color, "#") || len(color) != 7 {
						t.Errorf("Invalid hex color format at index %d: %s", i, color)
					}
				}
			},
		},
		{
			name: "transparent image",
			imageColors: []color.RGBA{
				{R: 255, G: 255, B: 255, A: 0}, // Transparent
			},
			width:       100,
			height:      100,
			expectError: false,
			validate: func(t *testing.T, result []string) {
				if len(result) != 2 {
					t.Errorf("Expected 2 colors, got %d", len(result))
				}
				// Should return empty strings for transparent image
				if result[0] != "" || result[1] != "" {
					t.Errorf("Expected empty colors for transparent image, got %v", result)
				}
			},
		},
		{
			name: "very small image",
			imageColors: []color.RGBA{
				{R: 128, G: 128, B: 128, A: 255},
			},
			width:       1,
			height:      1,
			expectError: false,
			validate: func(t *testing.T, result []string) {
				if len(result) != 2 {
					t.Errorf("Expected 2 colors, got %d", len(result))
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader, err := createTestImage(tt.width, tt.height, tt.imageColors)
			if err != nil {
				t.Fatalf("Failed to create test image: %v", err)
			}

			result, err := ExtractDominantColors(reader)
			if tt.expectError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			if !tt.expectError && tt.validate != nil {
				tt.validate(t, result)
			}
		})
	}
}

func TestExtractDominantColors_InvalidInput(t *testing.T) {
	// Test with invalid image data
	invalidReader := strings.NewReader("invalid image data")
	_, err := ExtractDominantColors(invalidReader)
	if err == nil {
		t.Error("Expected error for invalid image data")
	}
}

func TestExtractColors(t *testing.T) {
	// Create a simple test image
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))

	// Fill with red color
	red := color.RGBA{R: 255, G: 0, B: 0, A: 255}
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			img.Set(x, y, red)
		}
	}

	colors := extractColors(img, 10, 10)

	if len(colors) == 0 {
		t.Error("Expected some colors to be extracted")
	}

	// Check that extracted colors are reasonable
	for _, c := range colors {
		if c.R == 0 && c.G == 0 && c.B == 0 {
			t.Error("Extracted black color from red image")
		}
	}
}

func TestExtractColors_FilteringLogic(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))

	// Test with transparent pixels (should be filtered out)
	transparent := color.RGBA{R: 255, G: 0, B: 0, A: 50} // Low alpha
	for y := 0; y < 5; y++ {
		for x := 0; x < 10; x++ {
			img.Set(x, y, transparent)
		}
	}

	// Test with very dark pixels (should be filtered out)
	veryDark := color.RGBA{R: 5, G: 5, B: 5, A: 255}
	for y := 5; y < 10; y++ {
		for x := 0; x < 10; x++ {
			img.Set(x, y, veryDark)
		}
	}

	colors := extractColors(img, 10, 10)

	// Should extract very few or no colors due to filtering
	if len(colors) > 2 {
		t.Errorf("Expected few colors due to filtering, got %d", len(colors))
	}
}

func TestKMeansColors(t *testing.T) {
	tests := []struct {
		name        string
		colors      []RGB
		k           int
		expectedMin int
		expectedMax int
	}{
		{
			name:        "empty colors",
			colors:      []RGB{},
			k:           3,
			expectedMin: 0,
			expectedMax: 0,
		},
		{
			name: "single color",
			colors: []RGB{
				{R: 255, G: 0, B: 0},
			},
			k:           3,
			expectedMin: 1,
			expectedMax: 1,
		},
		{
			name: "multiple colors",
			colors: []RGB{
				{R: 255, G: 0, B: 0},
				{R: 255, G: 0, B: 0},
				{R: 0, G: 255, B: 0},
				{R: 0, G: 255, B: 0},
				{R: 0, G: 0, B: 255},
			},
			k:           3,
			expectedMin: 2, // Can be 2 or 3 due to K-means randomness
			expectedMax: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clusters := kMeansColors(tt.colors, tt.k)
			if len(clusters) < tt.expectedMin || len(clusters) > tt.expectedMax {
				t.Errorf("Expected %d-%d clusters, got %d", tt.expectedMin, tt.expectedMax, len(clusters))
			}

			// Verify clusters have counts
			for i, cluster := range clusters {
				if cluster.Count <= 0 {
					t.Errorf("Cluster %d has invalid count: %d", i, cluster.Count)
				}
			}
		})
	}
}

func TestColorDistance(t *testing.T) {
	tests := []struct {
		name     string
		c1       RGB
		c2       RGB
		expected float64
	}{
		{
			name:     "identical colors",
			c1:       RGB{R: 255, G: 0, B: 0},
			c2:       RGB{R: 255, G: 0, B: 0},
			expected: 0,
		},
		{
			name:     "black and white",
			c1:       RGB{R: 0, G: 0, B: 0},
			c2:       RGB{R: 255, G: 255, B: 255},
			expected: math.Sqrt(3 * 255 * 255),
		},
		{
			name:     "red and green",
			c1:       RGB{R: 255, G: 0, B: 0},
			c2:       RGB{R: 0, G: 255, B: 0},
			expected: math.Sqrt(2 * 255 * 255),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := colorDistance(tt.c1, tt.c2)
			if math.Abs(result-tt.expected) > 0.001 {
				t.Errorf("Expected distance %f, got %f", tt.expected, result)
			}
		})
	}
}

func TestRgbToHex(t *testing.T) {
	tests := []struct {
		name     string
		rgb      RGB
		expected string
	}{
		{
			name:     "red",
			rgb:      RGB{R: 255, G: 0, B: 0},
			expected: "#FF0000",
		},
		{
			name:     "green",
			rgb:      RGB{R: 0, G: 255, B: 0},
			expected: "#00FF00",
		},
		{
			name:     "blue",
			rgb:      RGB{R: 0, G: 0, B: 255},
			expected: "#0000FF",
		},
		{
			name:     "white",
			rgb:      RGB{R: 255, G: 255, B: 255},
			expected: "#FFFFFF",
		},
		{
			name:     "black",
			rgb:      RGB{R: 0, G: 0, B: 0},
			expected: "#000000",
		},
		{
			name:     "gray",
			rgb:      RGB{R: 128, G: 128, B: 128},
			expected: "#808080",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := rgbToHex(tt.rgb)
			if result != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestRGB_Struct(t *testing.T) {
	rgb := RGB{R: 255, G: 128, B: 64}

	if rgb.R != 255 {
		t.Errorf("Expected R=255, got %d", rgb.R)
	}
	if rgb.G != 128 {
		t.Errorf("Expected G=128, got %d", rgb.G)
	}
	if rgb.B != 64 {
		t.Errorf("Expected B=64, got %d", rgb.B)
	}
}

func TestColorCluster_Struct(t *testing.T) {
	cluster := ColorCluster{
		Color: RGB{R: 255, G: 0, B: 0},
		Count: 42,
	}

	expectedColor := RGB{R: 255, G: 0, B: 0}
	if !reflect.DeepEqual(cluster.Color, expectedColor) {
		t.Errorf("Expected color %+v, got %+v", expectedColor, cluster.Color)
	}
	if cluster.Count != 42 {
		t.Errorf("Expected count 42, got %d", cluster.Count)
	}
}

// Benchmark tests
func BenchmarkExtractDominantColors(b *testing.B) {
	reader, err := createSolidColorImage(200, 200, color.RGBA{R: 255, G: 128, B: 64, A: 255})
	if err != nil {
		b.Fatalf("Failed to create test image: %v", err)
	}

	// Read the image data once
	buf := new(bytes.Buffer)
	buf.ReadFrom(reader)
	imageData := buf.Bytes()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		reader := bytes.NewReader(imageData)
		_, err := ExtractDominantColors(reader)
		if err != nil {
			b.Fatalf("ExtractDominantColors failed: %v", err)
		}
	}
}

func BenchmarkKMeansColors(b *testing.B) {
	// Create test data
	colors := make([]RGB, 1000)
	for i := range colors {
		colors[i] = RGB{
			R: uint8(i % 256),
			G: uint8((i * 2) % 256),
			B: uint8((i * 3) % 256),
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		kMeansColors(colors, 5)
	}
}

func BenchmarkColorDistance(b *testing.B) {
	c1 := RGB{R: 255, G: 128, B: 64}
	c2 := RGB{R: 128, G: 255, B: 192}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		colorDistance(c1, c2)
	}
}

func BenchmarkRgbToHex(b *testing.B) {
	rgb := RGB{R: 255, G: 128, B: 64}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rgbToHex(rgb)
	}
}

// Test edge cases for image scaling
func TestExtractDominantColors_ImageScaling(t *testing.T) {
	tests := []struct {
		name   string
		width  int
		height int
	}{
		{"very large image", 1000, 1000},
		{"very wide image", 1000, 10},
		{"very tall image", 10, 1000},
		{"tiny image", 1, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader, err := createSolidColorImage(tt.width, tt.height, color.RGBA{R: 255, G: 128, B: 64, A: 255})
			if err != nil {
				t.Fatalf("Failed to create test image: %v", err)
			}

			result, err := ExtractDominantColors(reader)
			if err != nil {
				t.Errorf("ExtractDominantColors failed: %v", err)
			}

			if len(result) != 2 {
				t.Errorf("Expected 2 colors, got %d", len(result))
			}
		})
	}
}
