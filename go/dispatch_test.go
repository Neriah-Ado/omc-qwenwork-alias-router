package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginabi"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginapi"
)

func TestRegistrationDeclaresRoutingAndPassiveResources(t *testing.T) {
	value, err := handleMethod(pluginabi.MethodPluginRegister, nil)
	if err != nil {
		t.Fatal(err)
	}
	reg, ok := value.(registration)
	if !ok {
		t.Fatalf("registration type = %T", value)
	}
	if reg.SchemaVersion != pluginabi.SchemaVersion {
		t.Fatalf("schema version = %d, want %d", reg.SchemaVersion, pluginabi.SchemaVersion)
	}
	if !reg.Capabilities.ModelProvider || !reg.Capabilities.ModelRouter || !reg.Capabilities.Executor || !reg.Capabilities.ManagementAPI {
		t.Fatalf("unexpected capabilities: %+v", reg.Capabilities)
	}
	if reg.Capabilities.ExecutorModelScope != pluginapi.ExecutorModelScopeStatic {
		t.Fatalf("executor scope = %q, want static", reg.Capabilities.ExecutorModelScope)
	}
}

func TestRouteAliasTargetsQwenWorkProvider(t *testing.T) {
	raw, _ := json.Marshal(pluginapi.ModelRouteRequest{RequestedModel: "qwenwork--flash"})
	value, err := handleMethod(pluginabi.MethodModelRoute, raw)
	if err != nil {
		t.Fatal(err)
	}
	route, ok := value.(pluginapi.ModelRouteResponse)
	if !ok || !route.Handled {
		t.Fatalf("route = %+v", value)
	}
	if route.TargetKind != pluginapi.ModelRouteTargetProvider || route.Target != "qwenwork" || route.TargetModel != "qwenwork/flash" {
		t.Fatalf("unexpected route: %+v", route)
	}
}

func TestRouteAliasIgnoresUnknownModel(t *testing.T) {
	raw, _ := json.Marshal(pluginapi.ModelRouteRequest{RequestedModel: "other--flash"})
	value, err := handleMethod(pluginabi.MethodModelRoute, raw)
	if err != nil {
		t.Fatal(err)
	}
	route, ok := value.(pluginapi.ModelRouteResponse)
	if !ok || route.Handled {
		t.Fatalf("unknown model route = %+v", value)
	}
}

func TestEveryAliasRoutesToItsCatalogSource(t *testing.T) {
	for _, definition := range aliasDefs {
		t.Run(definition.alias, func(t *testing.T) {
			route := routeAlias("  " + strings.ToUpper(definition.alias) + "  ")
			if !route.Handled || route.TargetKind != pluginapi.ModelRouteTargetProvider ||
				route.Target != upstreamProvider || route.TargetModel != definition.source {
				t.Fatalf("route = %+v, want provider %q model %q", route, upstreamProvider, definition.source)
			}
		})
	}
}

func TestExecutorMethodsFailFastWithProviderGuidance(t *testing.T) {
	for _, method := range []string{
		pluginabi.MethodExecutorExecute,
		pluginabi.MethodExecutorExecuteStream,
		pluginabi.MethodExecutorCountTokens,
	} {
		t.Run(method, func(t *testing.T) {
			_, err := handleMethod(method, nil)
			pluginErr, ok := err.(*pluginabi.Error)
			if !ok {
				t.Fatalf("error = %T, want *pluginabi.Error", err)
			}
			if pluginErr.Code != "executor_unavailable" || pluginErr.HTTPStatus != 502 {
				t.Fatalf("unexpected executor error: %+v", pluginErr)
			}
			if !strings.Contains(pluginErr.Message, "configure the qwenwork OAuth provider") {
				t.Fatalf("error lacks prerequisite guidance: %q", pluginErr.Message)
			}
		})
	}
}
