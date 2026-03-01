package main

import (
	"context"
	"fmt"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

type ChatOpenAI struct {
	Ctx          context.Context
	ModelName    string
	SystemPrompt string
	RagContext   string
	Tools        []mcp.Tool
	Message      []openai.ChatCompletionAssistantMessageParam
	LLM          openai.Client
}

type LLMOption func(*ChatOpenAI)

func WithSystemPrompt(prompt string) LLMOption {
	return func(c *ChatOpenAI) {
		c.SystemPrompt = prompt
	}
}

func WithRagContext(ragContext string) LLMOption {
	return func(c *ChatOpenAI) {
		c.RagContext = ragContext
	}
}

func WithTools(tools []mcp.Tool) LLMOption {
	return func(c *ChatOpenAI) {
		c.Tools = tools
	}
}

func NewChatOpenAI(ctx context.Context, modelName string, opts ...LLMOption) *ChatOpenAI {
	if modelName == "" {
		panic("model name cannot be empty")
	}
	var (
		apiKey  = os.Getenv("OPENAI_AI")
		baseURL = os.Getenv("OPENAI_API_BASE_URL")
	)

	if apiKey == "" {
		panic("OPENAI_API environment variable is not set")
	}
	options := []option.RequestOption{
		option.WithAPIKey(apiKey),
	}
	if baseURL != "" {
		options = append(options, option.WithBaseURL(baseURL))
	}

	cli := openai.NewClient(options...)
	llm := &ChatOpenAI{
		Ctx:       ctx,
		ModelName: modelName,
		LLM:       cli,
	}

	for _, opt := range opts {
		opt(llm)
	}

	fmt.Println("successfully init chat  openai llm: ", llm.ModelName)
	return llm
}
func (c *ChatOpenAI) Chat(prompt string) (result string, toolCall []openai.ToolCallUnion) {
	// if prompt != "" {

	// }
}
