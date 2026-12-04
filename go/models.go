package main

import "github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginapi"

type aliasDef struct {
	source  string
	alias   string
	display string
	vision  bool
}

var aliasDefs = []aliasDef{
	{source: "qwenwork/flash", alias: "qwenwork--flash", display: "QwenWork · 标准", vision: true},
	{source: "qwenwork/pro", alias: "qwenwork--pro", display: "QwenWork · 高级"},
	{source: "qwenwork/qwen4-max", alias: "qwenwork--qwen4-max", display: "QwenWork · Qwen4-Max", vision: true},
	{source: "qwenwork/qwen3.8-max-preview", alias: "qwenwork--qwen3.8-max-preview", display: "QwenWork · Qwen3.8-Max", vision: true},
	{source: "qwenwork/qwen3.8-flash", alias: "qwenwork--qwen3.8-flash", display: "QwenWork · Qwen3.8-Flash", vision: true},
	{source: "qwenwork/minimax-m3.1-flash", alias: "qwenwork--minimax-m3.1-flash", display: "QwenWork · MiniMax-M3.1-Flash", vision: true},
	{source: "qwenwork/glm-5.4", alias: "qwenwork--glm-5.4", display: "QwenWork · GLM-5.4"},
	{source: "qwenwork/ling-3.1-flash", alias: "qwenwork--ling-3.1-flash", display: "QwenWork · Ling-3.1-Flash"},
	{source: "qwenwork/deepseek-flash", alias: "qwenwork--deepseek-flash", display: "QwenWork · DeepSeek-V4.1-Flash", vision: true},
	{source: "qwenwork/deepseek-v4-pro", alias: "qwenwork--deepseek-v4-pro", display: "QwenWork · Deepseek-V4-Pro"},
	{source: "qwenwork/glm-5.3", alias: "qwenwork--glm-5.3", display: "QwenWork · GLM-5.3"},
	{source: "qwenwork/glm-5.3-flash", alias: "qwenwork--glm-5.3-flash", display: "QwenWork · GLM-5.3-Flash", vision: true},
	{source: "qwenwork/kimi-k3.1-pro", alias: "qwenwork--kimi-k3.1-pro", display: "QwenWork · Kimi-K3.1-Pro", vision: true},
	{source: "qwenwork/step-5-preview", alias: "qwenwork--step-5-preview", display: "QwenWork · Step-5-Preview", vision: true},
}

func aliasModels() []pluginapi.ModelInfo {
	out := make([]pluginapi.ModelInfo, 0, len(aliasDefs))
	for _, item := range aliasDefs {
		modalities := []string{"text"}
		if item.vision {
			modalities = append(modalities, "image")
		}
		out = append(out, pluginapi.ModelInfo{
			ID:                         item.alias,
			Object:                     "model",
			OwnedBy:                    pluginProvider,
			Type:                       "chat",
			DisplayName:                item.display,
			SupportedGenerationMethods: []string{"chat"},
			InputTokenLimit:            1000000,
			OutputTokenLimit:           32768,
			ContextLength:              1000000,
			MaxCompletionTokens:        32768,
			SupportedInputModalities:   modalities,
			SupportedOutputModalities:  []string{"text"},
			UserDefined:                true,
		})
	}
	return out
}
