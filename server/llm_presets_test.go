package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// 预置目录是给表单用的静态数据，但它一旦写错（格式拼错、Base URL 少一段、模型名
// 说明漏了），用户拿到的就是一条跑不起来的配置——所以这里把"一个预置必须自洽"
// 的约束钉成用例。
func TestLLMPresetsWellFormed(t *testing.T) {
	presets := LLMPresets()
	if len(presets) == 0 {
		t.Fatal("presets 为空")
	}
	formats := map[string]bool{"openai": true, "anthropic": true, "openai-responses": true}
	seen := map[string]bool{}
	for _, p := range presets {
		if p.ID == "" || p.Label == "" {
			t.Fatalf("预置缺 id/label: %+v", p)
		}
		if seen[p.ID] {
			t.Fatalf("预置 id 重复: %s", p.ID)
		}
		seen[p.ID] = true
		if !formats[p.Format] {
			t.Fatalf("预置 %s 的 format=%q 不是 norma 支持的格式", p.ID, p.Format)
		}
		u, err := url.Parse(p.BaseURL)
		if err != nil || u.Scheme == "" || u.Host == "" {
			t.Fatalf("预置 %s 的 base_url 不可用: %q (err=%v)", p.ID, p.BaseURL, err)
		}
		// norma 直接拼 "/chat/completions" 等路径；结尾带斜杠会拼出 "//"。
		if strings.HasSuffix(p.BaseURL, "/") {
			t.Fatalf("预置 %s 的 base_url 不应以斜杠结尾: %q", p.ID, p.BaseURL)
		}
		if p.ModelPlaceholder == "" || p.ModelHint == "" || p.Notes == "" {
			t.Fatalf("预置 %s 缺模型示例/说明文案", p.ID)
		}
	}
}

// 端点本身不依赖 DB：handler 只序列化静态目录，所以这里用零值 Server 直接测。
func TestLLMPresetsHandler(t *testing.T) {
	s := &Server{}
	rec := httptest.NewRecorder()
	s.llmPresets(rec, httptest.NewRequest(http.MethodGet, "/api/llm/presets", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d，期望 200", rec.Code)
	}
	var body struct {
		Presets []LLMPreset `json:"presets"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("响应不是合法 JSON: %v", err)
	}
	if len(body.Presets) == 0 || body.Presets[0].ID != "anthropic" {
		t.Fatalf("预置列表应以 Anthropic 官方端点开头，实际 %+v", body.Presets)
	}
}
