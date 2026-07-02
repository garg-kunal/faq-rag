package llm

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
	return nil, nil
}

func (l *LLMService) CompleteText(prompt string) (string, error) {
	return "", nil
}
