package main

import (
	"encoding/json"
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
