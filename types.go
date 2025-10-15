package types

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type RequestBody struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type ResponseChoice struct {
	Message Message `json:"message"`
}

type ResponseFormat struct {
	Choices []ResponseChoice `json:"choices"`
}

type Honeycomb struct {
	Name string `json:"name"`
}
