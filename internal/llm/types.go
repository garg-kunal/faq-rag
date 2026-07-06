package llm

type OllamaEmbedReq struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

type OllamaEmbedRes struct {
	Embedding []float32 `json:"embedding"`
}

type OllamaGenerateReq struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type OllamaGenerateRes struct {
	Response string `json:"response"`
}
