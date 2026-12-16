package server

import (
	"net/http"
)

// 本文件是「新建模型配置」表单的预置模板目录（GET /api/llm/presets）。
//
// 一个预置只回答一个问题：**这个端点该怎么填**（格式 / Base URL / 模型名长什么样）。
// 它不写库、不建配置，前端点一下把表单填好，用户仍可逐项改——配置的唯一真值始终是
// llm_profiles 那一行，所以升级预置列表不会影响任何已存配置。

// LLMPreset is one starting point for the profile form.
type LLMPreset struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Format string `json:"format"` // anthropic | openai | openai-responses，与 llm.Format 一致
	// BaseURL 是 norma 会直接拼端点路径的那一段，所以语义随格式而变：
	//   openai          → 拼 "/chat/completions"
	//   openai-responses→ 拼 "/responses"
	//   anthropic       → 拼 "/v1/messages"
	BaseURL string `json:"base_url"`
	// ModelPlaceholder 是模型输入框的 placeholder（点击预置时若模型为空会填进去）。
	ModelPlaceholder string `json:"model_placeholder"`
	// ModelHint 说明该端点的模型名格式，是预置里最容易填错的一项。
	ModelHint string `json:"model_hint"`
	// Notes 是预置下方的一行情境说明（谁在用、要不要额外准备）。
	Notes string `json:"notes"`
	// DocURL 指向上游文档，前端渲染成可点链接（可选）。
	DocURL string `json:"doc_url,omitempty"`
}

// LLMPresets returns the preset catalog in display order. A fresh slice is built on
// every call so a caller can't mutate the shared table.
func LLMPresets() []LLMPreset {
	return []LLMPreset{
		{
			ID:               "anthropic",
			Label:            "Anthropic 官方",
			Format:           "anthropic",
			BaseURL:          "https://api.anthropic.com",
			ModelPlaceholder: "claude-opus-4-8",
			ModelHint:        "官方模型 ID，如 claude-opus-4-8",
			Notes:            "需要真实 API Key（sk-ant-…）。",
		},
		{
			ID:               "openai",
			Label:            "OpenAI 官方（Chat Completions）",
			Format:           "openai",
			BaseURL:          "https://api.openai.com/v1",
			ModelPlaceholder: "gpt-5.1",
			ModelHint:        "官方模型 ID，如 gpt-5.1",
			Notes:            "推理模型（o 系列 / GPT-5）需要把「上限字段名」改成 max_completion_tokens。",
		},
	}
}

// GET /api/llm/presets — the profile form's starting points.
func (s *Server) llmPresets(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"presets": LLMPresets()})
}
