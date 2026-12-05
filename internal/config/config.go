package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// Config is the root configuration structure.
type Config struct {
	// SourceDir is the directory containing the config file that produced this
	// Config. It is runtime metadata, not a TOML setting.
	SourceDir string `toml:"-"`

	Providers  map[string]ProviderConfig `toml:"providers"`
	Tools      ToolsConfig               `toml:"tools"`
	Policies   map[string]PolicyConfig   `toml:"policies"`
	Agents     map[string]AgentConfig    `toml:"agents"`
	Defaults   DefaultsConfig            `toml:"defaults"`
	UI         UIConfig                  `toml:"ui"`
	Sandbox    SandboxConfig             `toml:"sandbox"`
	Wake       WakeConfig                `toml:"wake"`
	Update     UpdateConfig              `toml:"update"`
	ATProto    ATProtoConfig             `toml:"atproto"`
	ATProtoAlt ATProtoConfig             `toml:"alt-atproto"`
	Telegram   TelegramConfig            `toml:"telegram"`
	Signal     SignalConfig              `toml:"signal"`
	Gateway    GatewayConfig             `toml:"gateway"`
	Embedding  EmbeddingConfig           `toml:"embedding"`
}

// EmbeddingConfig specifies the provider and model used for vector embeddings.
type EmbeddingConfig struct {
	Provider string `toml:"provider"` // provider name, e.g. "ollama"
	Model    string `toml:"model"`    // model name, e.g. "nomic-embed-text:latest"
}

// ATProtoConfig holds Bluesky/ATProto credentials and connection settings.
type ATProtoConfig struct {
	Handle         string `toml:"handle"`           // e.g. "alice.bsky.social"
	AppPassword    string `toml:"app_password"`     // direct value (fallback)
	AppPasswordEnv string `toml:"app_password_env"` // env var name (preferred)
	PDSURL         string `toml:"pds_url"`          // default "https://bsky.social"
}

// TelegramConfig holds credentials and run behavior for Telegram gateway.
type TelegramConfig struct {
	Enabled           bool              `toml:"enabled"`
	BotToken          string            `toml:"bot_token"`               // direct bot token value
	BotTokenEnv       string            `toml:"bot_token_env"`           // env var name (preferred)
	PollTimeoutSec    int               `toml:"poll_timeout_seconds"`    // getUpdates timeout
	RunDir            string            `toml:"run_dir"`                 // optional runs base directory
	Workspace         string            `toml:"workspace"`               // optional working directory for tool execution
	StreamResponses   bool              `toml:"stream_responses"`        // send chunk updates as they arrive
	VoiceReplies      bool              `toml:"voice_replies"`           // synthesize voice replies with V100_TTS_CMD
	VoiceReplyMode    string            `toml:"voice_reply_mode"`        // audio | audio+text
	StatusIntervalSec int               `toml:"status_interval_seconds"` // status update throttle
	AllowedChatIDs    []int64           `toml:"allowed_chat_ids"`        // whitelist of chat IDs
	Provider          string            `toml:"provider"`                // override defaults.provider for the ACP child (empty = inherit)
	Profile           string            `toml:"profile"`                 // gateway-wide default profile
	ChatProfiles      map[string]string `toml:"chat_profiles"`           // per-chat profile overrides
}

// SignalConfig holds signal-cli JSON-RPC gateway settings.
type SignalConfig struct {
	Enabled           bool              `toml:"enabled"`
	Account           string            `toml:"account"`                 // registered signal-cli account number
	Socket            string            `toml:"socket"`                  // unix socket path for signal-cli daemon
	TCP               string            `toml:"tcp"`                     // optional host:port for signal-cli daemon
	RPCMode           string            `toml:"rpc_mode"`                // socket | tcp | stdio
	ControlSocket     string            `toml:"control_socket"`          // unix socket for terminal prompt injection
	RunDir            string            `toml:"run_dir"`                 // optional runs base directory
	Workspace         string            `toml:"workspace"`               // optional working directory for tool execution
	StreamResponses   bool              `toml:"stream_responses"`        // send chunk updates as they arrive
	ConversationMode  string            `toml:"conversation_mode"`       // legacy | shared_account
	MessageFormat     string            `toml:"message_format"`          // plain | signal_markdown
	BotPrefix         string            `toml:"bot_prefix"`              // deterministic prefix for gateway-authored messages
	StatePath         string            `toml:"state_path"`              // restart state; the transcript remains in trace.jsonl
	VoiceReplies      bool              `toml:"voice_replies"`           // synthesize voice replies with V100_TTS_CMD
	VoiceReplyMode    string            `toml:"voice_reply_mode"`        // audio | audio+text
	StatusIntervalSec int               `toml:"status_interval_seconds"` // status update throttle
	AllowedNumbers    []string          `toml:"allowed_numbers"`         // whitelist of Signal sender numbers
	Provider          string            `toml:"provider"`                // override defaults.provider for the ACP child (empty = inherit)
	Profile           string            `toml:"profile"`                 // gateway-wide default profile
	ChatProfiles      map[string]string `toml:"chat_profiles"`           // per-number profile overrides
}

// GatewayConfig holds shared gateway profiles used by chat transports.
type GatewayConfig struct {
	Profiles map[string]GatewayProfile `toml:"profiles"`
}

// GatewayProfile constrains provider/runtime settings for a gateway chat.
type GatewayProfile struct {
	Tools               []string `toml:"tools"`
	Dangerous           []string `toml:"dangerous"`
	AllowedCommands     []string `toml:"allowed_commands"`
	Provider            string   `toml:"provider"`
	Model               string   `toml:"model"`
	Solver              string   `toml:"solver"`
	SystemPrompt        string   `toml:"system_prompt"`
	SystemPromptPath    string   `toml:"system_prompt_path"`
	NetworkTier         string   `toml:"network_tier"`
	BudgetSteps         int      `toml:"budget_steps"`
	BudgetTokens        int      `toml:"budget_tokens"`
	BudgetCostUSD       float64  `toml:"budget_cost_usd"`
	BudgetStepsSet      bool     `toml:"-"`
	BudgetTokensSet     bool     `toml:"-"`
	BudgetCostSet       bool     `toml:"-"`
	MaxHistoryMessages  int      `toml:"max_history_messages"` // 0 = unlimited, >0 = sliding window
	MaxToolCallsPerStep int      `toml:"max_tool_calls_per_step"`
	InspectionToolLimit int      `toml:"inspection_tool_limit"` // inspection-only tool calls before the watchdog stops tools (0 = default)
	VoiceReplies        *bool    `toml:"voice_replies"`
	VoiceReplyMode      string   `toml:"voice_reply_mode"`
	ReactionMode        string   `toml:"reaction_mode"`
	ReactionEmojis      []string `toml:"reaction_emojis"`
	// TriggerPrefix, when set (e.g. "!"), makes the agent reply only to
	// messages starting with it; other messages are kept as silent context.
	TriggerPrefix string `toml:"trigger_prefix"`
}

// UpdateConfig defines auto-update behavior.
type UpdateConfig struct {
	CheckInterval string `toml:"check_interval"` // e.g. "24h", "disabled"
}

// UIConfig defines terminal UI rendering preferences.
type UIConfig struct {
	Theme string `toml:"theme"` // v100 | mono | dracula | catppuccin | gruvbox | nord | rose-pine | tokyonight
}

// SandboxConfig defines the isolated execution environment.
type SandboxConfig struct {
	Enabled     bool    `toml:"enabled"`
	Backend     string  `toml:"backend"`      // host | docker
	Image       string  `toml:"image"`        // for docker backend
	NetworkTier string  `toml:"network_tier"` // off | research | open
	MemoryMB    int     `toml:"memory_mb"`
	CPUs        float64 `toml:"cpus"`
	ApplyBack   string  `toml:"apply_back"` // manual | on_success | never
}

// WakeConfig holds configuration for the continuous wake daemon.
type WakeConfig struct {
	Mode            string     `toml:"mode"`             // goal_generator | issue_worker | synthesis
	Objective       string     `toml:"objective"`        // optional explicit daemon objective
	Repo            string     `toml:"repo"`             // optional owner/repo for gh issue operations
	IssueLimit      int        `toml:"issue_limit"`      // open issues to consider per cycle
	Provider        string     `toml:"provider"`         // inherits defaults.provider if empty
	IntervalSeconds int        `toml:"interval_seconds"` // default 3600
	MaxBackoffSecs  int        `toml:"max_backoff_secs"` // default 86400
	MaxFailures     int        `toml:"max_failures"`     // 0 = unlimited
	BudgetSteps     int        `toml:"budget_steps"`     // default 10
	BudgetTokens    int        `toml:"budget_tokens"`    // default 50000
	BudgetCostUSD   float64    `toml:"budget_cost_usd"`  // default 0
	Task            string     `toml:"task"`             // task name for synthesis mode
	Tasks           []WakeTask `toml:"tasks,omitempty"`
}

// WakeTask defines a named multi-step task for synthesis wake mode.
type WakeTask struct {
	// SourceDir is the directory containing the standalone task definition.
	// It is runtime metadata, not a TOML setting.
	SourceDir   string         `toml:"-"`
	Name        string         `toml:"name"`
	Description string         `toml:"description"`
	Schedule    string         `toml:"schedule"` // e.g. "24h"
	Steps       []WakeTaskStep `toml:"steps"`
}

// WakeTaskStep is a single step within a wake task.
type WakeTaskStep struct {
	Name       string   `toml:"name"`
	Tool       string   `toml:"tool,omitempty"`
	Tools      []string `toml:"tools,omitempty"` // multi-tool allowlist; merged with Tool if both set
	Prompt     string   `toml:"prompt"`
	PromptPath string   `toml:"prompt_path,omitempty"` // optional path to external prompt file (.md/.txt)
}

// EnabledTools returns the deduplicated list of tools for this step.
func (s WakeTaskStep) EnabledTools() []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range append([]string{s.Tool}, s.Tools...) {
		if t != "" && !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	return out
}

// ProviderConfig holds per-provider settings.
type ProviderConfig struct {
	Type         string     `toml:"type"`
	DefaultModel string     `toml:"default_model"`
	BaseURL      string     `toml:"base_url"`
	Fallbacks    []string   `toml:"fallbacks"` // ordered list of provider names to try on failure
	Auth         AuthConfig `toml:"auth"`
}

// AuthConfig describes how to obtain credentials.
type AuthConfig struct {
	Env      string `toml:"env"`      // environment variable name
	Username string `toml:"username"` // for basic auth
	Password string `toml:"password"` // for basic auth
}

// ToolsConfig lists enabled and dangerous tools.
type ToolsConfig struct {
	Enabled   []string       `toml:"enabled"`
	Dangerous []string       `toml:"dangerous"`
	Env       ToolEnvConfig  `toml:"env"`
	Auth      ToolAuthConfig `toml:"auth"`
}

// ToolEnvConfig controls explicit environment passthrough for agent-run CLI tools.
type ToolEnvConfig struct {
	Allow  []string `toml:"allow"`
	Redact []string `toml:"redact"`
}

// ToolAuthConfig contains first-class auth contracts for CLI tool families.
type ToolAuthConfig struct {
	GitHub GitHubToolAuthConfig `toml:"github"`
}

// GitHubToolAuthConfig controls GitHub CLI credential passthrough.
type GitHubToolAuthConfig struct {
	Mode string `toml:"mode"` // disabled | env
	Env  string `toml:"env"`
}

// PolicyConfig holds specific named policies.
type PolicyConfig struct {
	// SourceDir is the directory containing the standalone policy definition.
	// It is runtime metadata, not a TOML setting.
	SourceDir           string `toml:"-"`
	SystemPromptPath    string `toml:"system_prompt_path"`
	SystemPrompt        string `toml:"system_prompt"` // inline prompt override
	MaxToolCallsPerStep int    `toml:"max_tool_calls_per_step"`
	Streaming           bool   `toml:"streaming"`
	MirrorToolResults   bool   `toml:"mirror_tool_results"`
}

// AgentConfig holds sub-agent persona definitions.
type AgentConfig struct {
	// SourceDir is the directory containing the standalone agent definition.
	// It is runtime metadata, not a TOML setting.
	SourceDir        string   `toml:"-"`
	SystemPrompt     string   `toml:"system_prompt"`
	SystemPromptPath string   `toml:"system_prompt_path"` // optional path to .md/.txt file containing the system prompt
	Tools            []string `toml:"tools"`
	Model            string   `toml:"model"`
	BudgetSteps      int      `toml:"budget_steps"`
	BudgetTokens     int      `toml:"budget_tokens"`
	BudgetCostUSD    float64  `toml:"budget_cost_usd"`
}

// DefaultsConfig holds run-level defaults.
type DefaultsConfig struct {
	Provider               string   `toml:"provider"`
	SmartProvider          string   `toml:"smart_provider"` // for router solver
	SubProvider            string   `toml:"sub_provider"`   // for rlm solver
	CheapProvider          string   `toml:"cheap_provider"` // for router solver
	Solver                 string   `toml:"solver"`         // react | plan_execute | router | dual_channel
	MaxReplans             int      `toml:"max_replans"`
	ConfirmTools           string   `toml:"confirm_tools"` // always | dangerous | never
	BudgetSteps            int      `toml:"budget_steps"`
	BudgetTokens           int      `toml:"budget_tokens"`
	BudgetCostUSD          float64  `toml:"budget_cost_usd"`
	ToolTimeoutMS          int      `toml:"tool_timeout_ms"`
	MaxToolCallsPerStep    int      `toml:"max_tool_calls_per_step"`
	InspectionToolLimit    int      `toml:"inspection_tool_limit"` // 0 = built-in default
	MemoryMode             string   `toml:"memory_mode"`
	MemoryMaxTokens        int      `toml:"memory_max_tokens"`
	ContextLimit           int      `toml:"context_limit"`
	Temperature            *float64 `toml:"temperature"`
	TopP                   *float64 `toml:"top_p"`
	TopK                   *int     `toml:"top_k"`
	MaxTokens              int      `toml:"max_tokens"`
	Seed                   *int     `toml:"seed"`
	MaxToolResultChars     int      `toml:"max_tool_result_chars"`
	CompressProtectRecent  int      `toml:"compress_protect_recent"`
	CompressProvider       string   `toml:"compress_provider"`
	VisionFallbackProvider string   `toml:"vision_fallback_provider"`
	MirrorToolResults      bool     `toml:"mirror_tool_results"`
	StaleToolElideSteps    int      `toml:"stale_tool_elide_steps"`
}

// DefaultConfig returns a built-in baseline configuration.
func DefaultConfig() *Config {
	return &Config{
		SourceDir: XDGConfigDir(),
		Providers: map[string]ProviderConfig{
			"smartrouter": {
				Type: "smartrouter",
			},
			"codex": {
				Type:         "codex",
				DefaultModel: "gpt-6.2-sol",
			},
			"openai": {
				Type:         "openai",
				DefaultModel: "gpt-4o",
				BaseURL:      "https://api.openai.com/v1",
				Auth:         AuthConfig{Env: "OPENAI_API_KEY"},
			},
			"ollama": {
				Type:         "ollama",
				DefaultModel: "qwen3.5:2b",
				BaseURL:      "http://localhost:11434",
			},
			"llamacpp": {
				Type:         "llamacpp",
				DefaultModel: "gemma-4-E2B-it-GGUF:Q8_0",
				BaseURL:      "http://127.0.0.1:19091/v1",
			},
			"gemini": {
				Type:         "gemini",
				DefaultModel: "gemini-2.5-flash",
			},
			"anthropic": {
				Fallbacks:    []string{"gemini", "openai"},
				Type:         "anthropic",
				DefaultModel: "claude-sonnet-5-5",
				Auth:         AuthConfig{Env: "ANTHROPIC_API_KEY"},
			},
			"claude": {
				Type:         "anthropic",
				DefaultModel: "claude-opus-5-5",
				Auth:         AuthConfig{Env: "ANTHROPIC_API_KEY"},
			},
			"minimax": {
				Type:         "minimax",
				DefaultModel: "MiniMax-M4",
				BaseURL:      "https://api.minimax.chat/v1",
				Auth:         AuthConfig{Env: "MINIMAX_API_KEY"},
			},
			"glm": {
				Type:         "glm",
				DefaultModel: "GLM-5.4",
				BaseURL:      "https://api.z.ai/api/coding/paas/v4",
				Auth:         AuthConfig{Env: "ZHIPU_API_KEY"},
			},
			"kimi": {
				Type:         "kimi",
				DefaultModel: "k3.1-pro",
				Auth:         AuthConfig{Env: "KIMI_CODE_API_KEY"},
			},
			"mistral": {
				Type:         "mistral",
				DefaultModel: "mistral-small-latest",
				BaseURL:      "https://api.mistral.ai/v1",
				Auth:         AuthConfig{Env: "MISTRAL_API_KEY"},
			},
		},
		Tools: ToolsConfig{
			Enabled: []string{
				"fs_read", "fs_write", "fs_list", "fs_mkdir", "fs_render_image", "sh",
				"git_status", "git_diff", "git_commit", "git_push", "curl_fetch", "web_extract", "web_search", "deep_research", "source_code", "news_fetch", "translate", "wiki", "project_search", "patch_apply", "agent", "dispatch", "orchestrate", "blackboard_read", "blackboard_write",
				"fingerprint", "sem_diff", "sem_impact", "sem_blame", "provenance_lookup", "inspect_tool", "reflect",
				"atproto_feed", "atproto_notifications", "atproto_upload_blob", "atproto_post", "atproto_create_record", "atproto_resolve", "atproto_get_follows", "atproto_get_followers", "atproto_get_profile", "atproto_follower_momentum", "atproto_graph_explorer", "atproto_community_detect", "atproto_engagement_health", "atproto_vibe_check", "atproto_daily_digest", "atproto_index", "atproto_recall", "atproto_anon_synth",
			},
			Dangerous: []string{"fs_write", "sh", "git_commit", "git_push", "patch_apply", "agent", "dispatch", "orchestrate", "blackboard_write", "fingerprint", "atproto_create_record"},
			Env: ToolEnvConfig{
				Redact: []string{"*_TOKEN", "*_SECRET", "*_PASSWORD", "*_KEY", "GH_TOKEN", "GITHUB_TOKEN"},
			},
			Auth: ToolAuthConfig{
				GitHub: GitHubToolAuthConfig{
					Mode: "disabled",
					Env:  "GH_TOKEN",
				},
			},
		},
		Agents: map[string]AgentConfig{
			"researcher": {
				SystemPrompt: "You are a researcher agent. Find and read relevant code and return concise findings. Do not modify files.",
				Tools:        []string{"fs_read", "fs_list", "project_search"},
				Model:        "",
				BudgetSteps:  10,
				BudgetTokens: 15000,
			},
			"coder": {
				SystemPrompt:  "You are an implementation agent. Read files first, then make focused code changes.",
				Tools:         []string{"fs_read", "fs_write", "patch_apply", "sh", "project_search"},
				Model:         "",
				BudgetSteps:   30,
				BudgetTokens:  50000,
				BudgetCostUSD: 0.0,
			},
			"reviewer": {
				SystemPrompt:  "You are a review agent. Review diffs for bugs, regressions, and risks.",
				Tools:         []string{"fs_read", "git_diff", "project_search"},
				Model:         "",
				BudgetSteps:   10,
				BudgetTokens:  15000,
				BudgetCostUSD: 0.0,
			},
		},
		Policies: map[string]PolicyConfig{
			"default": {
				SystemPromptPath:    "~/.config/v100/policies/default.md",
				MaxToolCallsPerStep: 50,
			},
		},
		Defaults: DefaultsConfig{
			Provider:              "glm",
			SmartProvider:         "glm",
			CheapProvider:         "glm",
			ConfirmTools:          "dangerous",
			BudgetSteps:           50,
			BudgetTokens:          1000000,
			ToolTimeoutMS:         30000,
			MaxToolCallsPerStep:   50,
			MemoryMode:            "auto",
			MemoryMaxTokens:       256,
			ContextLimit:          80000,
			MaxToolResultChars:    20000,
			CompressProtectRecent: 6,
			CompressProvider:      "glm",
			StaleToolElideSteps:   20,
		},
		Telegram: TelegramConfig{
			Enabled:           false,
			BotTokenEnv:       "V100_TELEGRAM_BOT_TOKEN",
			PollTimeoutSec:    30,
			RunDir:            "",
			Workspace:         "",
			StreamResponses:   true,
			VoiceReplyMode:    "audio+text",
			StatusIntervalSec: 2,
		},
		Signal: SignalConfig{
			Enabled:           false,
			RPCMode:           "socket",
			Socket:            "/run/signal-cli.sock",
			RunDir:            "",
			Workspace:         "",
			StreamResponses:   true,
			ConversationMode:  "legacy",
			MessageFormat:     "plain",
			VoiceReplyMode:    "audio+text",
			StatusIntervalSec: 2,
			ChatProfiles:      map[string]string{},
		},
		Gateway: GatewayConfig{
			Profiles: map[string]GatewayProfile{},
		},
		UI: UIConfig{
			Theme: "v100",
		},
		Sandbox: SandboxConfig{
			Enabled:     false,
			Backend:     "host",
			Image:       "google/v100-agent-runtime:latest",
			NetworkTier: "off",
			MemoryMB:    512,
			CPUs:        1.0,
			ApplyBack:   "manual",
		},
		Wake: WakeConfig{
			Mode:            "goal_generator",
			IssueLimit:      20,
			IntervalSeconds: 3600,
			MaxBackoffSecs:  86400,
			BudgetSteps:     10,
			BudgetTokens:    50000,
			BudgetCostUSD:   0.0,
		},
		Update: UpdateConfig{
			CheckInterval: "24h",
		},
		Embedding: EmbeddingConfig{
			Provider: "ollama",
			Model:    "nomic-embed-text:latest",
		},
	}
}

// DefaultTOML returns the default config as a TOML string.
func DefaultTOML() string {
	return `# v100 configuration
#
# Behavioral definitions can live beside this file:
# - agents/*.toml
# - tasks/*.toml or tasks/<name>/task.toml
# - policies/*.md, policies/*.txt, policies/*.toml, or policies/<name>/policy.toml

[providers.smartrouter]
type = "smartrouter"

[providers.codex]
type = "codex"
default_model = "gpt-6.2-sol"

[providers.openai]
type = "openai"
default_model = "gpt-4o"
base_url = "https://api.openai.com/v1"
[providers.openai.auth]
env = "OPENAI_API_KEY"

[providers.ollama]
type = "ollama"
default_model = "qwen3.5:2b"
base_url = "http://localhost:11434"

[providers.llamacpp]
type = "llamacpp"
default_model = "gemma-4-E2B-it-GGUF:Q8_0"
base_url = "http://127.0.0.1:19091/v1"

[providers.gemini]
type = "gemini"
default_model = "gemini-2.5-flash"

[providers.anthropic]
type = "anthropic"
default_model = "claude-sonnet-5-5"
fallbacks = ["gemini", "openai"]  # automatic failover on errors/429s
[providers.anthropic.auth]
env = "ANTHROPIC_API_KEY"

[providers.claude]
type = "anthropic"
default_model = "claude-opus-5-5"
[providers.claude.auth]
env = "ANTHROPIC_API_KEY"

[providers.minimax]
type = "minimax"
default_model = "MiniMax-M4"
base_url = "https://api.minimax.chat/v1"
[providers.minimax.auth]
env = "MINIMAX_API_KEY"

[providers.kimi]
type = "kimi"
default_model = "k3.1-pro"
[providers.kimi.auth]
env = "KIMI_CODE_API_KEY"

[providers.glm]
type = "glm"
default_model = "GLM-5.4"
base_url = "https://api.z.ai/api/coding/paas/v4"
[providers.glm.auth]
env = "ZHIPU_API_KEY"

[providers.mistral]
type = "mistral"
default_model = "mistral-small-latest"
[providers.mistral.auth]
env = "MISTRAL_API_KEY"

[embedding]
provider = "ollama"
model = "nomic-embed-text:latest"

[tools]
enabled = ["fs_read", "fs_write", "fs_list", "fs_mkdir", "fs_render_image", "sh", "git_status", "git_diff", "git_commit", "git_push", "curl_fetch", "web_extract", "web_search", "deep_research", "source_code", "news_fetch", "translate", "project_search", "patch_apply", "agent", "dispatch", "orchestrate", "blackboard_read", "blackboard_write", "fingerprint", "sem_diff", "sem_impact", "sem_blame", "provenance_lookup", "inspect_tool", "reflect", "atproto_feed", "atproto_notifications", "atproto_upload_blob", "atproto_post", "atproto_create_record", "atproto_resolve", "atproto_get_follows", "atproto_get_followers", "atproto_get_profile", "atproto_follower_momentum", "atproto_graph_explorer", "atproto_community_detect", "atproto_engagement_health", "atproto_vibe_check", "atproto_daily_digest", "atproto_index", "atproto_recall"]
dangerous = ["fs_write", "sh", "git_commit", "git_push", "patch_apply", "agent", "dispatch", "orchestrate", "blackboard_write", "fingerprint", "atproto_create_record"]

[tools.env]
allow = []                       # explicit env vars passed to shell tools, e.g. ["GH_TOKEN"]
redact = ["*_TOKEN", "*_SECRET", "*_PASSWORD", "*_KEY", "GH_TOKEN", "GITHUB_TOKEN"]

[tools.auth.github]
mode = "disabled"                # disabled | env; env passes the configured token var to gh
env = "GH_TOKEN"

[policies.default]
system_prompt_path = "~/.config/v100/policies/default.md"
max_tool_calls_per_step = 50

[defaults]
provider = "glm"              # use GLM subscription by default
smart_provider = "glm"        # frontier provider for smartrouter/router
cheap_provider = "glm"        # cheap/router tier; default avoids local Ollama fallback
confirm_tools = "dangerous"   # always | dangerous | never
budget_steps = 50
budget_tokens = 1000000
budget_cost_usd = 0.0
tool_timeout_ms = 30000
max_tool_calls_per_step = 50
memory_mode = "auto"       # always | auto | off
memory_max_tokens = 256    # approximate token budget for retrieved durable memory context
context_limit = 80000        # estimated token threshold; compress history when exceeded (0 = disabled)
max_tool_result_chars = 20000 # hard truncation for tool results (0 = disabled)
compress_protect_recent = 6   # recent messages protected from targeted compression
compress_provider = "glm"     # provider for compression calls (empty = main provider for cloud runs)
vision_fallback_provider = "" # provider to use for a turn with images when the active model lacks vision (empty = error instead)
mirror_tool_results = false   # when true, predict tool outputs and log hallucination coefficients

[ui]
theme = "v100"                 # v100 | mono | dracula | catppuccin | gruvbox | nord | rose-pine | tokyonight; override with V100_THEME or --theme

[sandbox]
enabled = false
backend = "host"            # host | docker
image = "google/v100-agent-runtime:latest"
network_tier = "off"        # off | research | open
memory_mb = 512
cpus = 1.0
apply_back = "manual"       # manual | on_success | never

[wake]
mode = "goal_generator"     # goal_generator | issue_worker
objective = ""              # optional daemon mission override
repo = ""                   # optional GitHub repo (owner/name) for issue_worker
issue_limit = 20
provider = ""               # empty = inherit defaults.provider
interval_seconds = 3600
max_backoff_secs = 86400
max_failures = 0            # 0 = unlimited
budget_steps = 10
budget_tokens = 50000
budget_cost_usd = 0.0

[update]
check_interval = "24h"

[telegram]
enabled = false
bot_token = ""
bot_token_env = "V100_TELEGRAM_BOT_TOKEN"
poll_timeout_seconds = 30
run_dir = ""                    # optional override of runs/ base directory
workspace = ""                  # optional override of workspace used by sessions
stream_responses = true         # stream agent responses via update notifications
voice_replies = false           # synthesize replies with V100_TTS_CMD
voice_reply_mode = "audio+text" # audio | audio+text
status_interval_seconds = 2
allowed_chat_ids = []            # optional allowlist; empty means allow all chats

[signal]
enabled = false
account = ""                     # registered signal-cli account, e.g. "+15145551234"
socket = "/run/signal-cli.sock"  # unix socket for signal-cli daemon
tcp = ""                         # optional host:port for signal-cli daemon
rpc_mode = "socket"              # socket | tcp | stdio
run_dir = ""                     # optional override of runs/ base directory
workspace = ""                   # optional override of workspace used by sessions
stream_responses = true          # stream agent responses via update notifications
conversation_mode = "legacy"    # legacy | shared_account
message_format = "plain"        # plain | signal_markdown
bot_prefix = ""                 # e.g. "🤖 " for gateway-authored messages
state_path = ""                 # optional restart-tolerant Signal state path
voice_replies = false            # synthesize replies with V100_TTS_CMD
voice_reply_mode = "audio+text"  # audio | audio+text
status_interval_seconds = 2
allowed_numbers = []             # optional allowlist; empty means allow all numbers
`
}

// Load reads and parses a TOML config file, expanding ~ in paths.
func Load(path string) (*Config, error) {
	// Try loading .env first if it exists in the current directory or parent
	_ = LoadDotEnv(".env")
	return loadConfigFile(path)
}

func loadConfigFile(path string) (*Config, error) {
	path = expandHome(path)
	sourceDir := configSourceDir(path)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("config: read %s: %w", path, err)
	}

	var cfg Config
	meta, err := toml.Decode(string(data), &cfg)
	if err != nil {
		return nil, fmt.Errorf("config: parse %s: %w", path, err)
	}
	markGatewayProfileBudgetFields(&cfg, meta)
	cfg.SourceDir = sourceDir
	applyProviderDefaults(&cfg, DefaultConfig())
	applyToolDefaults(&cfg.Tools, DefaultConfig().Tools)
	applyToolEnvDefaults(&cfg.Tools.Env, DefaultConfig().Tools.Env)
	applyToolAuthDefaults(&cfg.Tools.Auth, DefaultConfig().Tools.Auth)
	// Backward-compatible tool migrations for older config files.
	ensureString(&cfg.Tools.Enabled, "sh")
	ensureString(&cfg.Tools.Dangerous, "sh")
	ensureString(&cfg.Tools.Enabled, "git_push")
	ensureString(&cfg.Tools.Dangerous, "git_push")
	ensureString(&cfg.Tools.Enabled, "curl_fetch")
	ensureString(&cfg.Tools.Enabled, "web_extract")
	ensureString(&cfg.Tools.Enabled, "news_fetch")
	ensureString(&cfg.Tools.Enabled, "agent")
	ensureString(&cfg.Tools.Dangerous, "agent")
	ensureString(&cfg.Tools.Enabled, "dispatch")
	ensureString(&cfg.Tools.Dangerous, "dispatch")
	ensureString(&cfg.Tools.Enabled, "orchestrate")
	ensureString(&cfg.Tools.Dangerous, "orchestrate")
	ensureString(&cfg.Tools.Enabled, "blackboard_read")
	ensureString(&cfg.Tools.Enabled, "blackboard_write")
	ensureString(&cfg.Tools.Dangerous, "blackboard_write")
	ensureString(&cfg.Tools.Enabled, "sem_impact")
	ensureString(&cfg.Tools.Enabled, "sem_blame")
	ensureString(&cfg.Tools.Enabled, "provenance_lookup")
	ensureString(&cfg.Tools.Enabled, "inspect_tool")
	ensureString(&cfg.Tools.Enabled, "reflect")
	ensureString(&cfg.Tools.Enabled, "atproto_feed")
	ensureString(&cfg.Tools.Enabled, "atproto_notifications")
	ensureString(&cfg.Tools.Enabled, "atproto_upload_blob")
	ensureString(&cfg.Tools.Enabled, "atproto_post")
	ensureString(&cfg.Tools.Enabled, "atproto_create_record")
	ensureString(&cfg.Tools.Dangerous, "atproto_create_record")
	ensureString(&cfg.Tools.Enabled, "atproto_resolve")
	ensureString(&cfg.Tools.Enabled, "wiki")
	ensureString(&cfg.Tools.Enabled, "git_commit")
	ensureString(&cfg.Tools.Dangerous, "git_commit")
	ensureString(&cfg.Tools.Enabled, "atproto_get_follows")
	ensureString(&cfg.Tools.Enabled, "atproto_get_followers")
	ensureString(&cfg.Tools.Enabled, "atproto_get_profile")
	ensureString(&cfg.Tools.Enabled, "atproto_follower_momentum")
	ensureString(&cfg.Tools.Enabled, "atproto_graph_explorer")
	ensureString(&cfg.Tools.Enabled, "atproto_community_detect")
	ensureString(&cfg.Tools.Enabled, "atproto_engagement_health")
	ensureString(&cfg.Tools.Enabled, "atproto_vibe_check")
	ensureString(&cfg.Tools.Enabled, "atproto_daily_digest")
	ensureString(&cfg.Tools.Enabled, "atproto_index")
	ensureString(&cfg.Tools.Enabled, "atproto_recall")
	ensureString(&cfg.Tools.Enabled, "atproto_anon_synth")
	ensureString(&cfg.Tools.Enabled, "web_search")
	ensureString(&cfg.Tools.Enabled, "deep_research")
	ensureString(&cfg.Tools.Enabled, "source_code")
	ensureString(&cfg.Tools.Enabled, "translate")
	ensureString(&cfg.Tools.Enabled, "fs_render_image")
	ensureString(&cfg.Tools.Enabled, "fingerprint")
	ensureString(&cfg.Tools.Dangerous, "fingerprint")
	ensureString(&cfg.Tools.Enabled, "sem_diff")
	if len(cfg.Agents) == 0 {
		cfg.Agents = DefaultConfig().Agents
	}
	applyDefaultsConfig(&cfg.Defaults, DefaultConfig().Defaults)
	applyUIDefaults(&cfg.UI, DefaultConfig().UI)
	applySandboxDefaults(&cfg.Sandbox, DefaultConfig().Sandbox)
	applyWakeDefaults(&cfg.Wake, DefaultConfig().Wake)
	applyUpdateDefaults(&cfg.Update, DefaultConfig().Update)
	applyTelegramDefaults(&cfg.Telegram, DefaultConfig().Telegram)
	applySignalDefaults(&cfg.Signal, DefaultConfig().Signal)
	if cfg.Embedding.Provider == "" {
		cfg.Embedding.Provider = DefaultConfig().Embedding.Provider
	}
	if cfg.Embedding.Model == "" {
		cfg.Embedding.Model = DefaultConfig().Embedding.Model
	}
	if err := LoadBehaviorDirectories(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func markGatewayProfileBudgetFields(cfg *Config, meta toml.MetaData) {
	if cfg == nil || cfg.Gateway.Profiles == nil {
		return
	}
	for name, profile := range cfg.Gateway.Profiles {
		profile.BudgetStepsSet = meta.IsDefined("gateway", "profiles", name, "budget_steps")
		profile.BudgetTokensSet = meta.IsDefined("gateway", "profiles", name, "budget_tokens")
		profile.BudgetCostSet = meta.IsDefined("gateway", "profiles", name, "budget_cost_usd")
		cfg.Gateway.Profiles[name] = profile
	}
}

func applyProviderDefaults(cfg *Config, defaults *Config) {
	if cfg == nil || defaults == nil {
		return
	}
	if cfg.Providers == nil {
		cfg.Providers = make(map[string]ProviderConfig, len(defaults.Providers))
	}
	for name, pc := range defaults.Providers {
		if _, ok := cfg.Providers[name]; !ok {
			cfg.Providers[name] = pc
		}
	}
}

func applyToolDefaults(dst *ToolsConfig, defaults ToolsConfig) {
	if len(dst.Enabled) == 0 {
		dst.Enabled = append([]string(nil), defaults.Enabled...)
	}
	if len(dst.Dangerous) == 0 {
		dst.Dangerous = append([]string(nil), defaults.Dangerous...)
	}
}

func applyToolEnvDefaults(dst *ToolEnvConfig, defaults ToolEnvConfig) {
	if dst == nil {
		return
	}
	if len(dst.Redact) == 0 {
		dst.Redact = append([]string(nil), defaults.Redact...)
	}
}

func applyToolAuthDefaults(dst *ToolAuthConfig, defaults ToolAuthConfig) {
	if dst == nil {
		return
	}
	if strings.TrimSpace(dst.GitHub.Mode) == "" {
		dst.GitHub.Mode = defaults.GitHub.Mode
	}
	if strings.TrimSpace(dst.GitHub.Env) == "" {
		dst.GitHub.Env = defaults.GitHub.Env
	}
}

// LoadDotEnv is a minimal .env file parser.
func LoadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		// Remove quotes if present
		if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
			val = val[1 : len(val)-1]
		}
		if os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
	return scanner.Err()
}

// UserDataDir returns the user-local data directory (~/.v100/).
// Used for persistent data that should not live in any particular workspace,
// such as vector indexes and local caches.
func UserDataDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".v100")
}

// XDGConfigPath returns the default XDG config path for v100.
func XDGConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "v100", "config.toml")
}

func expandHome(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, path[2:])
	}
	return path
}

func ensureString(slice *[]string, val string) {
	for _, s := range *slice {
		if s == val {
			return
		}
	}
	*slice = append(*slice, val)
}

func applyUIDefaults(dst *UIConfig, defaults UIConfig) {
	if dst == nil {
		return
	}
	if strings.TrimSpace(dst.Theme) == "" {
		dst.Theme = defaults.Theme
	}
}

func applySandboxDefaults(dst *SandboxConfig, defaults SandboxConfig) {
	if strings.TrimSpace(dst.Backend) == "" {
		dst.Backend = defaults.Backend
	}
	if strings.TrimSpace(dst.Image) == "" {
		dst.Image = defaults.Image
	}
	if strings.TrimSpace(dst.NetworkTier) == "" {
		dst.NetworkTier = defaults.NetworkTier
	}
	if dst.MemoryMB <= 0 {
		dst.MemoryMB = defaults.MemoryMB
	}
	if dst.CPUs <= 0 {
		dst.CPUs = defaults.CPUs
	}
	if strings.TrimSpace(dst.ApplyBack) == "" {
		dst.ApplyBack = defaults.ApplyBack
	}
}

func applyWakeDefaults(dst *WakeConfig, defaults WakeConfig) {
	if dst == nil {
		return
	}
	if strings.TrimSpace(dst.Provider) == "" {
		dst.Provider = defaults.Provider
	}
	if strings.TrimSpace(dst.Mode) == "" {
		dst.Mode = defaults.Mode
	}
	if dst.IssueLimit == 0 {
		dst.IssueLimit = defaults.IssueLimit
	}
	if dst.IntervalSeconds == 0 {
		dst.IntervalSeconds = defaults.IntervalSeconds
	}
	if dst.MaxBackoffSecs == 0 {
		dst.MaxBackoffSecs = defaults.MaxBackoffSecs
	}
	if dst.BudgetSteps == 0 {
		dst.BudgetSteps = defaults.BudgetSteps
	}
	if dst.BudgetTokens == 0 {
		dst.BudgetTokens = defaults.BudgetTokens
	}
	if dst.BudgetCostUSD == 0 {
		dst.BudgetCostUSD = defaults.BudgetCostUSD
	}
}

func applyUpdateDefaults(dst *UpdateConfig, defaults UpdateConfig) {
	if dst == nil {
		return
	}
	if strings.TrimSpace(dst.CheckInterval) == "" {
		dst.CheckInterval = defaults.CheckInterval
	}
}

func applyTelegramDefaults(dst *TelegramConfig, defaults TelegramConfig) {
	if dst == nil {
		return
	}
	if strings.TrimSpace(dst.BotTokenEnv) == "" {
		dst.BotTokenEnv = defaults.BotTokenEnv
	}
	if dst.PollTimeoutSec <= 0 {
		dst.PollTimeoutSec = defaults.PollTimeoutSec
	}
	if dst.StatusIntervalSec <= 0 {
		dst.StatusIntervalSec = defaults.StatusIntervalSec
	}
	if strings.TrimSpace(dst.VoiceReplyMode) == "" {
		dst.VoiceReplyMode = defaults.VoiceReplyMode
	}
	if dst.ChatProfiles == nil {
		dst.ChatProfiles = map[string]string{}
	}
}

func applySignalDefaults(dst *SignalConfig, defaults SignalConfig) {
	if dst == nil {
		return
	}
	if strings.TrimSpace(dst.RPCMode) == "" {
		dst.RPCMode = defaults.RPCMode
	}
	if strings.TrimSpace(dst.Socket) == "" && strings.TrimSpace(dst.TCP) == "" {
		dst.Socket = defaults.Socket
	}
	if dst.StatusIntervalSec <= 0 {
		dst.StatusIntervalSec = defaults.StatusIntervalSec
	}
	if strings.TrimSpace(dst.VoiceReplyMode) == "" {
		dst.VoiceReplyMode = defaults.VoiceReplyMode
	}
	if strings.TrimSpace(dst.ConversationMode) == "" {
		dst.ConversationMode = defaults.ConversationMode
	}
	if strings.TrimSpace(dst.MessageFormat) == "" {
		dst.MessageFormat = defaults.MessageFormat
	}
	if dst.ChatProfiles == nil {
		dst.ChatProfiles = map[string]string{}
	}
}

func (cfg *Config) ResolveGatewayProfile(gatewayDefault string, chatProfiles map[string]string, chatID string) (string, GatewayProfile, bool) {
	if cfg == nil || cfg.Gateway.Profiles == nil {
		return "", GatewayProfile{}, false
	}
	name := strings.TrimSpace(gatewayDefault)
	if chatProfiles != nil {
		if chatName := strings.TrimSpace(chatProfiles[chatID]); chatName != "" {
			name = chatName
		}
	}
	if name == "" {
		return "", GatewayProfile{}, false
	}
	profile, ok := cfg.Gateway.Profiles[name]
	return name, profile, ok
}

func applyDefaultsConfig(dst *DefaultsConfig, defaults DefaultsConfig) {
	if dst.Provider == "" {
		dst.Provider = defaults.Provider
	}
	if dst.SmartProvider == "" {
		dst.SmartProvider = defaults.SmartProvider
	}
	if dst.CheapProvider == "" {
		dst.CheapProvider = defaults.CheapProvider
	}
	if dst.Solver == "" {
		dst.Solver = defaults.Solver
	}
	if dst.ConfirmTools == "" {
		dst.ConfirmTools = defaults.ConfirmTools
	}
	if dst.BudgetSteps == 0 {
		dst.BudgetSteps = defaults.BudgetSteps
	}
	if dst.BudgetTokens == 0 {
		dst.BudgetTokens = defaults.BudgetTokens
	}
	if dst.BudgetCostUSD == 0 {
		dst.BudgetCostUSD = defaults.BudgetCostUSD
	}
	if dst.ToolTimeoutMS == 0 {
		dst.ToolTimeoutMS = defaults.ToolTimeoutMS
	}
	if dst.MaxToolCallsPerStep == 0 {
		dst.MaxToolCallsPerStep = defaults.MaxToolCallsPerStep
	}
	if dst.MemoryMode == "" {
		dst.MemoryMode = defaults.MemoryMode
	}
	if dst.MemoryMaxTokens == 0 {
		dst.MemoryMaxTokens = defaults.MemoryMaxTokens
	}
	if dst.ContextLimit == 0 {
		dst.ContextLimit = defaults.ContextLimit
	}
	if dst.MaxToolResultChars == 0 {
		dst.MaxToolResultChars = defaults.MaxToolResultChars
	}
	if dst.CompressProtectRecent == 0 {
		dst.CompressProtectRecent = defaults.CompressProtectRecent
	}
	if dst.CompressProvider == "" {
		dst.CompressProvider = defaults.CompressProvider
	}
	if dst.VisionFallbackProvider == "" {
		dst.VisionFallbackProvider = defaults.VisionFallbackProvider
	}
}
