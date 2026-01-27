package engine

import "time"

const (
	// DefaultBaseURL is the default Ollama API URL
	DefaultBaseURL = "http://localhost:11434"

	// DefaultModel is the default primary model
	DefaultModel = "llama3.2"

	// DefaultFallbackModel is the default fallback model
	DefaultFallbackModel = "phi3:mini"

	// DefaultTimeout is the default client timeout
	DefaultTimeout = 120 * time.Second

	// DefaultTemperature is the default generation temperature
	DefaultTemperature = 0.7

	// APIPathTags is the API path for listing models
	APIPathTags = "/api/tags"

	// APIPathChat is the API path for chat completions
	APIPathChat = "/api/chat"

	// APIPathGenerate is the API path for raw generation
	APIPathGenerate = "/api/generate"
)
