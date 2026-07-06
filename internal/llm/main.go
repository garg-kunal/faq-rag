package llm

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
)

type LLMInterface interface {
	EmbedText(text string) ([]float32, error)
	CompleteText(prompt string) (string, error)
}

type LLMService struct{}

var _ LLMInterface = new(LLMService)

func InitLLMService() *LLMService {
	return &LLMService{}
}

func (l *LLMService) EmbedText(text string) ([]float32, error) {
	url := os.Getenv("OLLAMA_URL")

	payload := OllamaEmbedReq{Model: "nomic-embed-text", Prompt: text}
	jsonData, _ := json.Marshal(payload)

	resp, err := http.Post(url+"/api/embeddings", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var res OllamaEmbedRes
	json.NewDecoder(resp.Body).Decode(&res)
	return res.Embedding, nil
}

func (l *LLMService) CompleteText(prompt string) (string, error) {
	url := os.Getenv("OLLAMA_URL")

	// Using standard LLaMA3 or any local generative model
	payload := OllamaGenerateReq{Model: "llama3.1", Prompt: prompt, Stream: false}
	jsonData, _ := json.Marshal(payload)

	resp, err := http.Post(url+"/api/generate", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var res OllamaGenerateRes
	json.NewDecoder(resp.Body).Decode(&res)
	return res.Response, nil
}
