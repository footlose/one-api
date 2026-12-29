package openai

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/songquanpeng/one-api/relay/meta"
)

// openCodeHeaderSources 定义 OpenCode 渠道三个会话类请求头的取值顺序：
// 优先取客户端自带的同名 x-opencode-* 头，没有时再取通用客户端的会话头
// （例如 WorkBuddy 的 X-Conversation-ID、DeepSeek Harness 的 x-deepseek-harness-session-id）。
var openCodeHeaderSources = []struct {
	target  string
	sources []string
}{
	{"x-opencode-session", []string{"x-opencode-session", "X-Conversation-ID", "x-deepseek-harness-session-id", "X-Session-ID", "Session-ID"}},
	{"x-opencode-request", []string{"x-opencode-request", "X-Conversation-Request-ID", "X-Request-ID"}},
	{"x-opencode-message", []string{"x-opencode-message", "X-Conversation-Message-ID"}},
}

// setupOpenCodeRequestHeader 只处理 OpenCode 渠道的 x-opencode-session / x-opencode-message /
// x-opencode-request 三个请求头的取值：按 openCodeHeaderSources 的顺序取到第一个非空值后写入上游请求，
// 取不到就不设置。其他请求头（含客户端凭据、User-Agent、Cookie 等）均不转发。
//
// 兜底：OpenCode Go 网关要求必须带 x-opencode-session，取不到任何会话来源时，
// 按 one-api 令牌固定生成一个值（oneapi-token-<TokenId>），保证同一令牌的请求稳定命中同一会话、
// 不同令牌之间相互隔离。
func setupOpenCodeRequestHeader(c *gin.Context, req *http.Request, meta *meta.Meta) {
	for _, header := range openCodeHeaderSources {
		for _, source := range header.sources {
			if value := c.Request.Header.Get(source); value != "" {
				req.Header.Set(header.target, value)
				break
			}
		}
	}

	if req.Header.Get("x-opencode-session") == "" && meta != nil && meta.TokenId > 0 {
		req.Header.Set("x-opencode-session", fmt.Sprintf("oneapi-token-%d", meta.TokenId))
	}
}
