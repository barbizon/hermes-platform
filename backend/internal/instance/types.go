package instance

// EnvVars is the typed representation of an instance's .env file. Every
// secret/config value Hermes reads at startup lives here. Field names map
// 1:1 to the env-var names in ~/.hermes/.env.
type EnvVars struct {
	OpenAIAPIKey string `json:"openaiApiKey"`

	SlackBotToken         string `json:"slackBotToken"`
	SlackAppToken         string `json:"slackAppToken"`
	SlackAllowedUsers     string `json:"slackAllowedUsers"`
	SlackHomeChannel      string `json:"slackHomeChannel"`
	SlackHomeChannelName  string `json:"slackHomeChannelName"`

	CoralogixAPIKey   string `json:"coralogixApiKey"`
	CoralogixEndpoint string `json:"coralogixEndpoint"`

	CompanyAPIBaseURL string `json:"companyApiBaseUrl"`
	CompanyAPIToken  string `json:"companyApiToken"`

	CodeRoot string `json:"codeRoot"`

	ConfigServerURL string `json:"configServerUrl"`
	JWTSigningKey   string `json:"jwtSigningKey"`
	JWTIssuer       string `json:"jwtIssuer"`

	ZendeskBaseURL  string `json:"zendeskBaseUrl"`
	ZendeskEmail    string `json:"zendeskEmail"`
	ZendeskAPIToken string `json:"zendeskApiToken"`

	GrooveBOProdURL      string `json:"grooveBoProdUrl"`
	GrooveBOProdEmail    string `json:"grooveBoProdEmail"`
	GrooveBOProdPassword string `json:"grooveBoProdPassword"`
}

// Config is the typed representation of the user-editable subset of
// ~/.hermes/config.yaml. Everything else in config.yaml is templated with
// sane defaults — see configfile.go.
type Config struct {
	Model            string   `json:"model"`            // e.g. "gpt-5.4-mini" or "openai/gpt-4.1"
	Provider         string   `json:"provider"`         // "auto" | "openai-codex" | "nous" | "anthropic" | …
	ReasoningEffort  string   `json:"reasoningEffort"`  // low | medium | high
	MaxTurns         int      `json:"maxTurns"`
	MemoryCharLimit  int      `json:"memoryCharLimit"`
	UserCharLimit    int      `json:"userCharLimit"`
	Skills           []string `json:"skills"`           // skills bound to SLACK_HOME_CHANNEL
	DisabledToolsets []string `json:"disabledToolsets"`
	// CopyHostAuth, when true at create time, copies ~/.hermes/auth.json
	// from the host into the instance's volume so Codex/Nous/OAuth-based
	// auth works without re-logging in. Only consulted on Create.
	CopyHostAuth bool `json:"copyHostAuth"`
}

func DefaultConfig() Config {
	return Config{
		Model:           "gpt-4.1",
		Provider:        "openai-direct",
		ReasoningEffort: "medium",
		MaxTurns:        30,
		MemoryCharLimit: 2200,
		UserCharLimit:   1375,
		Skills:          []string{"coralogix_logs", "remember"},
		DisabledToolsets: []string{
			"browser", "web_search", "code_execution", "shell", "filesystem",
		},
		CopyHostAuth: false,
	}
}
