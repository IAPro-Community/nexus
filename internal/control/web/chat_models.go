package web

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/IAPro-Community/nexus/internal/control/launcher"
)

// chatModelSuggestions lists model names worth offering for an account: the
// list codex keeps for it, or the aliases claude documents. Any other name can
// still be typed.
func chatModelSuggestions(provider, profileHome string) []string {
	switch provider {
	case "claude":
		return []string{"fable", "opus", "sonnet", "haiku"}
	case "codex":
		data, err := os.ReadFile(filepath.Join(profileHome, "models_cache.json"))
		if err != nil {
			return nil
		}
		var cache struct {
			Models []struct {
				Slug       string `json:"slug"`
				Visibility string `json:"visibility"`
			} `json:"models"`
		}
		if json.Unmarshal(data, &cache) != nil {
			return nil
		}
		var models []string
		for _, model := range cache.Models {
			if model.Slug != "" && model.Visibility != "hide" {
				models = append(models, model.Slug)
			}
		}
		return models
	}
	return nil
}

func chatModelsFor(provider, profile string) []string {
	home, err := launcher.ProviderProfileHome(provider, profile)
	if err != nil {
		return nil
	}
	return chatModelSuggestions(provider, home)
}
