package main

import "testing"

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
		if model.ID != aliasDefs[i].alias || model.DisplayName != aliasDefs[i].display {
			t.Fatalf("model %d does not match alias definition", i)
		}
		if model.OwnedBy != pluginProvider {
			t.Fatalf("model %q owner = %q, want %q", model.ID, model.OwnedBy, pluginProvider)
		}
	}
}
