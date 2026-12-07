package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

const upstreamProvider = "qwenwork"

//go:embed catalog.json
var catalogSnapshot []byte

type catalogDocument struct {
	SchemaVersion int            `json:"schema_version"`
	Source        catalogSource  `json:"source"`
	Models        []catalogModel `json:"models"`
}

type catalogSource struct {
	Repository string `json:"repository"`
	Path       string `json:"path"`
	Ref        string `json:"ref"`
	CommitDate string `json:"commit_date"`
}

type catalogModel struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Vision      bool   `json:"vision"`
}

var aliasDefs = loadAliasDefs()

func loadAliasDefs() []aliasDef {
	var document catalogDocument
	if err := json.Unmarshal(catalogSnapshot, &document); err != nil {
		panic(fmt.Sprintf("decode embedded QwenWork catalog: %v", err))
	}
	if document.SchemaVersion != 1 {
		panic(fmt.Sprintf("unsupported QwenWork catalog schema %d", document.SchemaVersion))
	}
	if document.Source.Repository == "" || document.Source.Path == "" || document.Source.Ref == "" {
		panic("embedded QwenWork catalog has incomplete source metadata")
	}
	if len(document.Models) == 0 {
		panic("embedded QwenWork catalog is empty")
	}

	definitions := make([]aliasDef, 0, len(document.Models))
	seen := make(map[string]struct{}, len(document.Models))
	for _, model := range document.Models {
		id := strings.TrimSpace(model.ID)
		if id == "" || id != strings.ToLower(id) || strings.ContainsAny(id, " /\\") {
			panic(fmt.Sprintf("invalid QwenWork model ID %q", model.ID))
		}
		if strings.TrimSpace(model.Name) == "" {
			panic(fmt.Sprintf("QwenWork model %q has no display name", id))
		}
		if _, exists := seen[id]; exists {
			panic(fmt.Sprintf("duplicate QwenWork model %q", id))
		}
		seen[id] = struct{}{}
		definitions = append(definitions, aliasDef{
			source:  upstreamProvider + "/" + id,
			alias:   upstreamProvider + "--" + id,
			display: upstreamProviderLabel + " · " + model.Name,
			vision:  model.Vision,
		})
	}
	return definitions
}

const upstreamProviderLabel = "QwenWork"
