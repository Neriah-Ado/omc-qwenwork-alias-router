package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAliasDefinitionsAreUniqueAndPrefixed(t *testing.T) {
	if len(aliasDefs) != 14 {
		t.Fatalf("alias count = %d, want 14", len(aliasDefs))
	}
	seen := make(map[string]string, len(aliasDefs))
	for _, item := range aliasDefs {
		if item.alias == "" || item.source == "" {
			t.Fatalf("incomplete alias definition: %+v", item)
		}
		if previous, exists := seen[item.alias]; exists {
			t.Fatalf("duplicate alias %q for %q and %q", item.alias, previous, item.source)
		}
		seen[item.alias] = item.source
	}
}

func TestAliasModelsExposeClientPrefix(t *testing.T) {
	models := aliasModels()
	if len(models) != len(aliasDefs) {
		t.Fatalf("model count = %d, want %d", len(models), len(aliasDefs))
	}
	for i, model := range models {
		definition := aliasDefs[i]
		if model.ID != definition.alias || model.DisplayName != definition.display {
			t.Fatalf("model %d does not match alias definition", i)
		}
		if model.OwnedBy != pluginProvider {
			t.Fatalf("model %q owner = %q, want %q", model.ID, model.OwnedBy, pluginProvider)
		}
		wantModalities := []string{"text"}
		if definition.vision {
			wantModalities = append(wantModalities, "image")
		}
		if strings.Join(model.SupportedInputModalities, ",") != strings.Join(wantModalities, ",") {
			t.Fatalf("model %q modalities = %v, want %v", model.ID, model.SupportedInputModalities, wantModalities)
		}
	}
}

func TestCatalogSnapshotIsTraceableAndDerivesAliases(t *testing.T) {
	var document catalogDocument
	if err := json.Unmarshal(catalogSnapshot, &document); err != nil {
		t.Fatal(err)
	}
	if document.SchemaVersion != 1 || len(document.Models) != 14 {
		t.Fatalf("unexpected catalog snapshot: schema=%d models=%d", document.SchemaVersion, len(document.Models))
	}
	if document.Source.Repository != "https://github.com/wangxiaoshuai136/cpa-plugin-qwork-oauth" ||
		document.Source.Path != "internal/cpa/models.go" || len(document.Source.Ref) != 40 {
		t.Fatalf("catalog source is not traceable: %+v", document.Source)
	}
	for i, model := range document.Models {
		definition := aliasDefs[i]
		if definition.alias != upstreamProvider+"--"+model.ID || definition.source != upstreamProvider+"/"+model.ID {
			t.Fatalf("alias %d does not derive from catalog model %q", i, model.ID)
		}
		if definition.display != upstreamProviderLabel+" · "+model.Name || definition.vision != model.Vision {
			t.Fatalf("alias metadata does not match catalog model %q", model.ID)
		}
	}
}
