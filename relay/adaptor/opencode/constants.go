package opencode

// OpenCode Go 网关（https://opencode.ai/docs/go/）
// OpenAI 兼容入口：https://opencode.ai/inference/go/openai
// 鉴权方式：Authorization: Bearer $OPENCODE_API_KEY
// 说明：Go 网关要求请求携带 x-opencode-session 头，否则返回 MissingSessionID；
// 模型清单取自 https://opencode.ai/inference/go/v1/models。

var ModelList = []string{
	"deepseek-v4.1-flash",
	"deepseek-v4-pro",
	"glm-5.3",
	"grok-4.7",
	"glm-5.3-flash",
	"gpt-5.6-luna",
	"gpt-6-luna",
	"claude-haiku-5-5",
	"kimi-k3",
	"mimo-v2.6-flash",
	"mimo-v2.6-pro",
	"minimax-m3",
	"minimax-m3.1-flash",
	"qwen3.8-max",
	"qwen3.8-flash",
	"qwen3.7-plus",
	"kimi-k3.1-pro",
	"iceman-contributor-free",
	"gemini-4-argon",
	"hy4",
	"qwen4-max",
	"longcat-2.5",
	"step-5",
	"hy4-flash",
	"beam-contributor",
	"glm-5.4",
	"minimax-m4",
	"muse-ember-1.1",
	"deepseek-v4.1-flash-fast",
	"glm-5.3-fast",
	"kimi-k3.1-pro-fast",
	"kimi-k3.2-flash",
	"subq-savant-1.4",
	"subq-savant-1.5",
	"text-embedding-3-small",
	"qwen3-embedding-8b",
	"gemini-embedding-2",
}
