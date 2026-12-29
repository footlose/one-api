package openai

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/songquanpeng/one-api/relay/meta"
)

func newOpenCodeTestContext(headers map[string]string) (*gin.Context, *http.Request) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	c.Request = req
	return c, req
}

// WorkBuddy 的会话类请求头映射为 x-opencode-*，其余客户端请求头不转发
func TestSetupOpenCodeRequestHeaderMapWorkBuddySessionHeaders(t *testing.T) {
	c, _ := newOpenCodeTestContext(map[string]string{
		"Authorization":             "Bearer sk-one-api-token",
		"X-Conversation-ID":         "conv-abc",
		"X-Conversation-Request-ID": "conv-req-1",
		"X-Conversation-Message-ID": "conv-msg-1",
		"X-Request-ID":              "req-xyz",
		"X-IDE-Type":                "WorkBuddy",
		"User-Agent":                "WorkBuddy/5.13.2",
		"Cookie":                    "secret=1",
	})
	target := httptest.NewRequest(http.MethodPost, "https://opencode.ai/inference/openai/v1/chat/completions", nil)
	m := &meta.Meta{TokenId: 7}

	setupOpenCodeRequestHeader(c, target, m)

	if got := target.Header.Get("x-opencode-session"); got != "conv-abc" {
		t.Fatalf("x-opencode-session = %q, want X-Conversation-ID value", got)
	}
	if got := target.Header.Get("x-opencode-request"); got != "conv-req-1" {
		t.Fatalf("x-opencode-request = %q, want X-Conversation-Request-ID value", got)
	}
	if got := target.Header.Get("x-opencode-message"); got != "conv-msg-1" {
		t.Fatalf("x-opencode-message = %q, want X-Conversation-Message-ID value", got)
	}
	// 除这三个头外不额外设置其他请求头
	for _, k := range []string{"Authorization", "X-Conversation-ID", "User-Agent", "Cookie", "X-IDE-Type", "x-opencode-extra"} {
		if got := target.Header.Get(k); got != "" {
			t.Fatalf("%s should not be set, got %q", k, got)
		}
	}
}

// 客户端自带 x-opencode-* 时优先用客户端原值
func TestSetupOpenCodeRequestHeaderPreferClientOpenCodeHeader(t *testing.T) {
	c, _ := newOpenCodeTestContext(map[string]string{
		"x-opencode-session":        "native-session",
		"x-opencode-message":        "native-message",
		"X-Conversation-ID":         "conv-abc",
		"X-Conversation-Message-ID": "conv-msg-1",
		"X-Request-ID":              "req-xyz",
	})
	target := httptest.NewRequest(http.MethodPost, "https://opencode.ai/inference/openai/v1/chat/completions", nil)
	m := &meta.Meta{TokenId: 7}

	setupOpenCodeRequestHeader(c, target, m)

	if got := target.Header.Get("x-opencode-session"); got != "native-session" {
		t.Fatalf("x-opencode-session = %q, want client native value kept", got)
	}
	if got := target.Header.Get("x-opencode-message"); got != "native-message" {
		t.Fatalf("x-opencode-message = %q, want client native value kept", got)
	}
	// 没有 X-Conversation-Request-ID 时回退到 X-Request-ID
	if got := target.Header.Get("x-opencode-request"); got != "req-xyz" {
		t.Fatalf("x-opencode-request = %q, want X-Request-ID fallback", got)
	}
}

// DeepSeek Harness 的会话头映射为 x-opencode-session
func TestSetupOpenCodeRequestHeaderMapDeepSeekHarnessSessionHeader(t *testing.T) {
	c, _ := newOpenCodeTestContext(map[string]string{
		"x-deepseek-harness-session-id": "dsh-session-123",
		"x-deepseek-harness-user-id":    "dsh-user-1",
		"x-deepseek-harness-compact":    "1",
	})
	target := httptest.NewRequest(http.MethodPost, "https://opencode.ai/inference/go/openai/v1/chat/completions", nil)
	m := &meta.Meta{TokenId: 7}

	setupOpenCodeRequestHeader(c, target, m)

	if got := target.Header.Get("x-opencode-session"); got != "dsh-session-123" {
		t.Fatalf("x-opencode-session = %q, want DeepSeek Harness session id", got)
	}
	// 除三个 x-opencode-* 外，其他头不转发
	for _, k := range []string{"x-deepseek-harness-session-id", "x-deepseek-harness-user-id", "x-deepseek-harness-compact"} {
		if got := target.Header.Get(k); got != "" {
			t.Fatalf("%s should not be forwarded, got %q", k, got)
		}
	}
}

// 取不到会话来源时，x-opencode-session 按令牌固定生成兜底值；request / message 不设置
func TestSetupOpenCodeRequestHeaderFallbackSessionByToken(t *testing.T) {
	c, _ := newOpenCodeTestContext(nil)
	target := httptest.NewRequest(http.MethodPost, "https://opencode.ai/inference/go/openai/v1/chat/completions", nil)
	m := &meta.Meta{TokenId: 7, TokenName: "wb"}

	setupOpenCodeRequestHeader(c, target, m)

	if got := target.Header.Get("x-opencode-session"); got != "oneapi-token-7" {
		t.Fatalf("x-opencode-session = %q, want fallback oneapi-token-7", got)
	}
	for _, k := range []string{"x-opencode-request", "x-opencode-message"} {
		if got := target.Header.Get(k); got != "" {
			t.Fatalf("%s should not be set, got %q", k, got)
		}
	}
}

// 客户端自带或映射到会话头时，不使用令牌兜底值
func TestSetupOpenCodeRequestHeaderNoFallbackWhenSessionPresent(t *testing.T) {
	c, _ := newOpenCodeTestContext(map[string]string{
		"X-Conversation-ID": "conv-abc",
	})
	target := httptest.NewRequest(http.MethodPost, "https://opencode.ai/inference/go/openai/v1/chat/completions", nil)
	m := &meta.Meta{TokenId: 7}

	setupOpenCodeRequestHeader(c, target, m)

	if got := target.Header.Get("x-opencode-session"); got != "conv-abc" {
		t.Fatalf("x-opencode-session = %q, want mapped conv-abc, not fallback", got)
	}
}

// 令牌信息缺失（TokenId<=0）时不生成兜底值
func TestSetupOpenCodeRequestHeaderNoTokenNoHeader(t *testing.T) {
	c, _ := newOpenCodeTestContext(nil)
	target := httptest.NewRequest(http.MethodPost, "https://opencode.ai/inference/go/openai/v1/chat/completions", nil)
	m := &meta.Meta{}

	setupOpenCodeRequestHeader(c, target, m)

	for _, k := range []string{"x-opencode-session", "x-opencode-request", "x-opencode-message"} {
		if got := target.Header.Get(k); got != "" {
			t.Fatalf("%s should not be set, got %q", k, got)
		}
	}
}
