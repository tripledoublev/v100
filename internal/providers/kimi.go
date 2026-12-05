package providers

import (
	"context"
	"fmt"
	"os"
	"strings"
)

const kimiCodeURL = "https://api.kimi.ai/coding/v1"
const kimiDefaultModel = "k3.1-pro"

// KimiProvider uses a Kimi Code Console key and the subscription endpoint.
type KimiProvider struct {
	*OpenAIProvider
}

func NewKimiProvider(authEnv, model string) (*KimiProvider, error) {
	if authEnv == "" {
		authEnv = "KIMI_CODE_API_KEY"
	}
	if strings.TrimSpace(os.Getenv(authEnv)) == "" {
		return nil, fmt.Errorf("kimi: set %s to a Kimi Code Console key", authEnv)
	}
	if model == "" {
		model = kimiDefaultModel
	}
	base, err := NewOpenAIProvider(authEnv, kimiCodeURL, model)
	if err != nil {
		return nil, err
	}
	base.subscription = true
	return &KimiProvider{OpenAIProvider: base}, nil
}

func (p *KimiProvider) Name() string { return "kimi" }

func (p *KimiProvider) Metadata(_ context.Context, model string) (ModelMetadata, error) {
	if model == "" {
		model = p.defaultModel
	}
	contextSize := 128000
	switch model {
	case "k3.1-pro", "k3-256k":
		contextSize = 256000 // K3.1 Pro's 1M limit depends on membership tier.
	case "k3.1-pro-highspeed", "k3":
		contextSize = 1000000
	}
	return ModelMetadata{Model: model, ContextSize: contextSize, IsFree: true}, nil
}

func (p *KimiProvider) Embed(context.Context, EmbedRequest) (EmbedResponse, error) {
	return EmbedResponse{}, fmt.Errorf("kimi: embeddings are unavailable on the subscription endpoint")
}

func (p *KimiProvider) Models() []ModelInfo {
	return []ModelInfo{
		{Name: kimiDefaultModel, Description: "K3.1 Pro (plan-dependent)"},
		{Name: "k3.1-pro-highspeed", Description: "K3.1 Pro Highspeed (Pro and above)"},
		{Name: "k3", Description: "K3 with 1M context"},
		{Name: "k3-256k", Description: "K3 with 256K context"},
		{Name: "kimi-for-coding", Description: "K2.8 Preview (plan-dependent)"},
		{Name: "kimi-for-coding-highspeed", Description: "K2.7 Code HighSpeed (Pro and above)"},
	}
}
