package llm

import "context"

// Client abstracts the LLM provider used by the game master.
type Client struct {
	baseURL string
	timeout int
}

// Config holds LLM client settings.
type Config struct {
	BaseURL string `json:"base_url"`
	Timeout int    `json:"timeout_seconds"`
}

// NewClient creates a new LLM client with the given config.
func NewClient(c Config) *Client {
	return &Client{
		baseURL: c.BaseURL,
		timeout: c.Timeout,
	}
}

// GenerateNarrative asks the LLM for a narrative passage.
func (c *Client) GenerateNarrative(ctx context.Context, prompt string) (string, error) {
	_ = ctx // future: make HTTP call to LLM provider
	return "", nil
}
