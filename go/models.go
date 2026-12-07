package main

import "github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginapi"

type aliasDef struct {
	source  string
	alias   string
	display string
	vision  bool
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
