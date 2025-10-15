package util

import (
	"strings"
	"testing"
)

func TestXOREncrypt(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		key      string
		expected func(string) bool // function to validate result
	}{
		{
			name: "normal text",
			text: "hello world",
			key:  "mykey",
			expected: func(result string) bool {
				return result != "" && result != "hello world"
			},
		},
		{
			name: "empty text",
			text: "",
			key:  "mykey",
			expected: func(result string) bool {
				return result == ""
			},
		},
		{
			name: "special characters",
			text: "hello@#$%^&*()_+world",
			key:  "secretkey",
			expected: func(result string) bool {
				return result != "" && result != "hello@#$%^&*()_+world"
			},
		},
		{
			name: "unicode text",
			text: "🌟 Hello 世界",
			key:  "unicode-key",
			expected: func(result string) bool {
				return result != "" && result != "🌟 Hello 世界"
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := XOREncrypt(tt.text, tt.key)
			if !tt.expected(result) {
				t.Errorf("XOREncrypt(%q, %q) = %q, validation failed", tt.text, tt.key, result)
			}
		})
	}
}

func TestXORDecrypt(t *testing.T) {
	tests := []struct {
		name          string
		text          string
		key           string
		expectedError bool
	}{
		{
			name:          "normal text",
			text:          "hello world",
			key:           "mykey",
			expectedError: false,
		},
		{
			name:          "empty text",
			text:          "",
			key:           "mykey",
			expectedError: false,
		},
		{
			name:          "special characters",
			text:          "hello@#$%^&*()_+world",
			key:           "secretkey",
			expectedError: false,
		},
		{
			name:          "unicode text",
			text:          "🌟 Hello 世界",
			key:           "unicode-key",
			expectedError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Encrypt first, then decrypt
			encrypted := XOREncrypt(tt.text, tt.key)
			decrypted := XORDecrypt(encrypted, tt.key)

			if decrypted != tt.text {
				t.Errorf("XORDecrypt(XOREncrypt(%q, %q), %q) = %q, expected %q",
					tt.text, tt.key, tt.key, decrypted, tt.text)
			}
		})
	}
}

func TestXORDecrypt_InvalidBase64(t *testing.T) {
	// Test with invalid base64 input
	result := XORDecrypt("invalid-base64!", "key")
	if result != "invalid-base64!" {
		t.Errorf("Expected invalid base64 to return unchanged, got %q", result)
	}
}

func TestXORDecrypt_EmptyString(t *testing.T) {
	result := XORDecrypt("", "key")
	if result != "" {
		t.Errorf("Expected empty string to return empty, got %q", result)
	}
}

func TestBuildSafeURL(t *testing.T) {
	tests := []struct {
		name        string
		basePath    string
		params      map[string]string
		expected    string
		expectError bool
	}{
		{
			name:     "simple URL with one param",
			basePath: "https://example.com",
			params:   map[string]string{"q": "search"},
			expected: "https://example.com?q=search",
		},
		{
			name:     "URL with multiple params",
			basePath: "https://example.com/path",
			params: map[string]string{
				"q":    "search",
				"page": "1",
				"size": "10",
			},
			expected: "https://example.com/path?page=1&q=search&size=10",
		},
		{
			name:     "URL with empty param values",
			basePath: "https://example.com",
			params: map[string]string{
				"q":     "search",
				"empty": "",
				"page":  "1",
			},
			expected: "https://example.com?page=1&q=search",
		},
		{
			name:     "URL with special characters in params",
			basePath: "https://example.com",
			params: map[string]string{
				"q":   "hello world",
				"tag": "go+programming",
			},
			expected: "https://example.com?q=hello+world&tag=go%2Bprogramming",
		},
		{
			name:     "URL already with query params",
			basePath: "https://example.com?existing=value",
			params: map[string]string{
				"new": "param",
			},
			expected: "https://example.com?existing=value&new=param",
		},
		{
			name:     "empty params map",
			basePath: "https://example.com",
			params:   map[string]string{},
			expected: "https://example.com",
		},
		{
			name:        "invalid URL",
			basePath:    "://invalid-url",
			params:      map[string]string{"q": "search"},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := BuildSafeURL(tt.basePath, tt.params)

			if tt.expectError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
			if !tt.expectError && result != tt.expected {
				t.Errorf("BuildSafeURL(%q, %v) = %q, expected %q",
					tt.basePath, tt.params, result, tt.expected)
			}
		})
	}
}

func TestBuildOgHTML(t *testing.T) {
	tests := []struct {
		name          string
		data          PostOgPreviewData
		expectedParts []string
		expectError   bool
	}{
		{
			name: "complete data",
			data: PostOgPreviewData{
				Type:        "article",
				Title:       "Test Article",
				Description: "This is a test article",
				URL:         "https://example.com/article",
				Image:       "https://example.com/image.jpg",
				ImageWidth:  "1200",
				ImageHeight: "630",
				SiteName:    "Example Site",
				Card:        "summary_large_image",
				Site:        "@example",
			},
			expectedParts: []string{
				"<title>Test Article</title>",
				`<meta property="og:type" content="article"`,
				`<meta property="og:title" content="Test Article"`,
				`<meta property="og:description" content="This is a test article"`,
				`<meta property="og:url" content="https://example.com/article"`,
				`<meta property="og:image" content="https://example.com/image.jpg"`,
				`<meta property="og:image:width" content="1200"`,
				`<meta property="og:image:height" content="630"`,
				`<meta property="og:site_name" content="Example Site"`,
				`<meta name="twitter:card" content="summary_large_image"`,
				`<meta name="twitter:site" content="@example"`,
			},
		},
		{
			name: "minimal data",
			data: PostOgPreviewData{
				Title: "Minimal Title",
			},
			expectedParts: []string{
				"<title>Minimal Title</title>",
				`<meta property="og:title" content="Minimal Title"`,
			},
		},
		{
			name: "empty data",
			data: PostOgPreviewData{},
			expectedParts: []string{
				"<!DOCTYPE html>",
				"<html lang=\"en\">",
				"</html>",
			},
		},
		{
			name: "data with special characters",
			data: PostOgPreviewData{
				Title:       "Article with \"quotes\" & <tags>",
				Description: "Description with special chars: <>&\"'",
			},
			expectedParts: []string{
				"<title>Article with &#34;quotes&#34; &amp; &lt;tags&gt;</title>",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := BuildOgHTML(tt.data)

			if tt.expectError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			if !tt.expectError {
				for _, part := range tt.expectedParts {
					if !strings.Contains(result, part) {
						t.Errorf("Expected HTML to contain %q, but it didn't.\nGenerated HTML:\n%s",
							part, result)
					}
				}
			}
		})
	}
}

func TestPostOgPreviewData_Struct(t *testing.T) {
	data := PostOgPreviewData{
		Type:        "article",
		Title:       "Test",
		Description: "Description",
		URL:         "https://example.com",
		Image:       "https://example.com/image.jpg",
		ImageWidth:  "1200",
		ImageHeight: "630",
		SiteName:    "Site",
		Card:        "summary",
		Site:        "@site",
	}

	// Verify all fields are accessible
	if data.Type != "article" {
		t.Errorf("Expected Type to be 'article', got %q", data.Type)
	}
	if data.Title != "Test" {
		t.Errorf("Expected Title to be 'Test', got %q", data.Title)
	}
	// Test other fields as needed
}

func TestConstant(t *testing.T) {
	if ENCRYPTION_KEY != "hivemind-secret-key-2024" {
		t.Errorf("Expected ENCRYPTION_KEY to be 'hivemind-secret-key-2024', got %q", ENCRYPTION_KEY)
	}
}

// Benchmark tests
func BenchmarkXOREncrypt(b *testing.B) {
	text := "This is a sample text for encryption benchmarking"
	key := "benchmark-key"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		XOREncrypt(text, key)
	}
}

func BenchmarkXORDecrypt(b *testing.B) {
	text := "This is a sample text for decryption benchmarking"
	key := "benchmark-key"
	encrypted := XOREncrypt(text, key)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		XORDecrypt(encrypted, key)
	}
}

func BenchmarkBuildSafeURL(b *testing.B) {
	basePath := "https://example.com/path"
	params := map[string]string{
		"q":    "search term",
		"page": "1",
		"size": "10",
		"sort": "date",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		BuildSafeURL(basePath, params)
	}
}

func BenchmarkBuildOgHTML(b *testing.B) {
	data := PostOgPreviewData{
		Type:        "article",
		Title:       "Benchmark Article",
		Description: "This is a benchmark article for testing HTML generation performance",
		URL:         "https://example.com/benchmark",
		Image:       "https://example.com/benchmark.jpg",
		ImageWidth:  "1200",
		ImageHeight: "630",
		SiteName:    "Benchmark Site",
		Card:        "summary_large_image",
		Site:        "@benchmark",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		BuildOgHTML(data)
	}
}

// Test edge cases for URL building
func TestBuildSafeURL_EdgeCases(t *testing.T) {
	tests := []struct {
		name        string
		basePath    string
		params      map[string]string
		expectError bool
	}{
		{
			name:     "relative path",
			basePath: "/relative/path",
			params:   map[string]string{"param": "value"},
		},
		{
			name:     "path with fragment",
			basePath: "https://example.com/path#fragment",
			params:   map[string]string{"param": "value"},
		},
		{
			name:     "nil params map",
			basePath: "https://example.com",
			params:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := BuildSafeURL(tt.basePath, tt.params)

			if tt.expectError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

// Test XOR encryption/decryption with different key lengths
func TestXORWithDifferentKeyLengths(t *testing.T) {
	text := "Hello, World! This is a longer text to test XOR encryption."

	keys := []string{
		"a",     // single character
		"short", // shorter than text
		"very-long-key-that-is-longer-than-the-text-being-encrypted", // longer than text
	}

	for _, key := range keys {
		t.Run("key_length_"+string(rune(len(key))), func(t *testing.T) {
			encrypted := XOREncrypt(text, key)
			decrypted := XORDecrypt(encrypted, key)

			if decrypted != text {
				t.Errorf("XOR round-trip failed with key length %d", len(key))
			}
		})
	}
}
