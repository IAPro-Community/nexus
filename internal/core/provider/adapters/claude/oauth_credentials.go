package claude

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type claudeOAuthCredential struct {
	AccessToken      string
	RefreshToken     string
	Email            string
	SubscriptionType string
	Scopes           []string
	ExpiresAt        time.Time
	HasExpiry        bool
}

func readClaudeOAuthCredentials(home string) (claudeOAuthCredential, bool, error) {
	path := filepath.Join(home, ".claude", ".credentials.json")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return claudeOAuthCredential{}, false, nil
	}
	if err != nil {
		return claudeOAuthCredential{}, false, err
	}
	var document map[string]any
	if err := json.Unmarshal(data, &document); err != nil {
		return claudeOAuthCredential{}, false, fmt.Errorf("decode Claude credentials: %w", err)
	}
	rawOAuth, exists := document["claudeAiOauth"]
	if !exists || rawOAuth == nil {
		return claudeOAuthCredential{}, false, nil
	}
	oauth, ok := rawOAuth.(map[string]any)
	if !ok {
		return claudeOAuthCredential{}, false, fmt.Errorf("claude credentials contain an invalid claudeAiOauth block")
	}
	credential := claudeOAuthCredential{
		AccessToken:      stringValue(oauth["accessToken"]),
		RefreshToken:     stringValue(oauth["refreshToken"]),
		Email:            stringValue(oauth["email"]),
		SubscriptionType: stringValue(oauth["subscriptionType"]),
		Scopes:           stringSliceValue(oauth["scopes"]),
	}
	credential.ExpiresAt, credential.HasExpiry = parseClaudeExpiry(oauth["expiresAt"])
	return credential, true, nil
}

func stringValue(value any) string {
	text, _ := value.(string)
	return strings.TrimSpace(text)
}

func stringSliceValue(value any) []string {
	switch typed := value.(type) {
	case string:
		return strings.Fields(typed)
	case []any:
		values := make([]string, 0, len(typed))
		for _, item := range typed {
			if text := stringValue(item); text != "" {
				values = append(values, text)
			}
		}
		return values
	default:
		return nil
	}
}

func (c claudeOAuthCredential) expired(now time.Time) bool {
	return c.HasExpiry && !now.Before(c.ExpiresAt)
}
