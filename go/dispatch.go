package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginabi"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginapi"
)

const pluginProvider = "qwenwork-alias"

var pluginVersion = "0.1.2"

type registration struct {
	SchemaVersion uint32             `json:"schema_version"`
	Metadata      pluginapi.Metadata `json:"metadata"`
	Capabilities  capabilities       `json:"capabilities"`
}

type capabilities struct {
	ModelProvider         bool                         `json:"model_provider"`
	ModelRouter           bool                         `json:"model_router"`
	Executor              bool                         `json:"executor"`
	ExecutorModelScope    pluginapi.ExecutorModelScope `json:"executor_model_scope"`
	ExecutorInputFormats  []string                     `json:"executor_input_formats,omitempty"`
	ExecutorOutputFormats []string                     `json:"executor_output_formats,omitempty"`
	ManagementAPI         bool                         `json:"management_api"`
}

func handleMethod(method string, request []byte) (any, error) {
	switch method {
	case pluginabi.MethodPluginRegister, pluginabi.MethodPluginReconfigure:
		return registration{
			SchemaVersion: pluginabi.SchemaVersion,
			Metadata: pluginapi.Metadata{
				Name:             "OMC QwenWork Alias Router",
				Version:          pluginVersion,
				Author:           "Neriah-Ado",
				GitHubRepository: "https://github.com/Neriah-Ado/omc-qwenwork-alias-router",
				Logo:             "/v0/resource/plugins/omc-qwenwork-alias-router/logo.png",
			},
			Capabilities: capabilities{
				ModelProvider:         true,
				ModelRouter:           true,
				Executor:              true,
				ExecutorModelScope:    pluginapi.ExecutorModelScopeStatic,
				ExecutorInputFormats:  []string{"chat-completions"},
				ExecutorOutputFormats: []string{"chat-completions"},
				ManagementAPI:         true,
			},
		}, nil
	case pluginabi.MethodModelStatic, pluginabi.MethodModelForAuth:
		return pluginapi.ModelResponse{Provider: pluginProvider, Models: aliasModels()}, nil
	case pluginabi.MethodModelRoute:
		var req pluginapi.ModelRouteRequest
		if err := json.Unmarshal(request, &req); err != nil {
			return nil, fmt.Errorf("decode model route request")
		}
		return routeAlias(req.RequestedModel), nil
	case pluginabi.MethodExecutorIdentifier:
		return map[string]string{"identifier": pluginProvider}, nil
	case pluginabi.MethodExecutorExecute, pluginabi.MethodExecutorExecuteStream, pluginabi.MethodExecutorCountTokens:
		return nil, executorUnavailableError()
	case pluginabi.MethodManagementRegister:
		return pluginapi.ManagementRegistrationResponse{Resources: []pluginapi.ResourceRoute{
			{Path: "/logo.png", Description: "OMC QwenWork Alias Router logo"},
			{Path: "/omc.json", Description: "OMC plugin declaration"},
		}}, nil
	case pluginabi.MethodManagementHandle:
		return handleManagement(request)
	default:
		return nil, pluginabi.NewError("unknown_method", "unknown method: "+method, http.StatusNotFound)
	}
}

func executorUnavailableError() *pluginabi.Error {
	return pluginabi.NewError(
		"executor_unavailable",
		"qwenwork alias router does not execute requests; configure the qwenwork OAuth provider",
		http.StatusBadGateway,
	)
}

func routeAlias(requested string) pluginapi.ModelRouteResponse {
	key := strings.ToLower(strings.TrimSpace(requested))
	for _, item := range aliasDefs {
		if key == item.alias {
			return pluginapi.ModelRouteResponse{
				Handled:     true,
				TargetKind:  pluginapi.ModelRouteTargetProvider,
				Target:      upstreamProvider,
				TargetModel: item.source,
				Reason:      "qwenwork alias route",
			}
		}
	}
	return pluginapi.ModelRouteResponse{Handled: false}
}
