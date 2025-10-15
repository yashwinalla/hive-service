package util

import (
	"bytes"
	"encoding/base64"
	"html/template"
	"net/url"
)

const ENCRYPTION_KEY = "hivemind-secret-key-2024"

type PostOgPreviewData struct {
	// Open Graph
	Type        string
	Title       string
	Description string
	URL         string
	Image       string
	ImageWidth  string
	ImageHeight string
	SiteName    string

	// Twitter
	Card string
	Site string
}

var postOgTemplate = template.Must(template.New("og").Parse(`<!DOCTYPE html>
<html lang="en">
<head>

	<meta charset="UTF-8">
	<title>{{.Title}}</title>
	<meta name="viewport" content="width=device-width, initial-scale=1" />

	<!-- Open Graph -->
	<meta property="og:type" content="{{.Type}}" />
	<meta property="og:title" content="{{.Title}}" />
	<meta property="og:description" content="{{.Description}}" />
	<meta property="og:url" content="{{.URL}}" />
	<meta property="og:image" content="{{.Image}}" />
	<meta property="og:image:width" content="{{.ImageWidth}}" />
	<meta property="og:image:height" content="{{.ImageHeight}}" />
	<meta property="og:site_name" content="{{.SiteName}}" />

	<!-- Twitter -->
	<meta name="twitter:card" content="{{.Card}}" />
	<meta name="twitter:title" content="{{.Title}}" />
	<meta name="twitter:description" content="{{.Description}}" />
	<meta name="twitter:url" content="{{.URL}}" />
	<meta name="twitter:image" content="{{.Image}}" />
	<meta name="twitter:site" content="{{.Site}}" />

</head>
<body></body>
</html>`))

func XOREncrypt(text, key string) string {
	if text == "" {
		return text
	}
	result := make([]byte, len(text))
	for i := 0; i < len(text); i++ {
		result[i] = text[i] ^ key[i%len(key)]
	}
	return base64.StdEncoding.EncodeToString(result)
}

func XORDecrypt(encryptedText, key string) string {
	if encryptedText == "" {
		return encryptedText
	}
	decoded, err := base64.StdEncoding.DecodeString(encryptedText)
	if err != nil {
		return encryptedText
	}
	result := make([]byte, len(decoded))
	for i := 0; i < len(decoded); i++ {
		result[i] = decoded[i] ^ key[i%len(key)]
	}
	return string(result)
}

func BuildSafeURL(basePath string, params map[string]string) (string, error) {
	u, err := url.Parse(basePath)
	if err != nil {
		return "", err
	}
	q := u.Query()
	for key, value := range params {
		if value != "" {
			q.Set(key, value)
		}
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func BuildOgHTML(data PostOgPreviewData) (string, error) {
	var buf bytes.Buffer
	err := postOgTemplate.Execute(&buf, data)
	if err != nil {
		return "", err
	}
	return buf.String(), nil
}
