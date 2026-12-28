package providers

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/Twigpine/zero/internal/config"
	"github.com/Twigpine/zero/internal/providercatalog"
	"github.com/Twigpine/zero/internal/providers/providerio"
)

const codexCLIAccountPrefix = "codex-cli:"

type codexCLITokens struct {
	AccessToken string `json:"access_token"`
	AccountID   string `json:"account_id"`
}

func codexCLIPath(profile config.ProviderProfile) string {
	if providercatalog.NormalizeID(profile.CatalogID) != "chatgpt" ||
		strings.TrimSuffix(strings.TrimSpace(profile.BaseURL), "/") != providercatalog.CodexBaseURL ||
		len(profile.OAuthLoginCandidates()) == 0 || profile.APIKeyEnv != "" || len(profile.CustomHeaders) != 0 {
		return ""
	}
	dir := strings.TrimSpace(os.Getenv("CODEX_HOME"))
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		dir = filepath.Join(home, ".codex")
	}
	if !filepath.IsAbs(dir) {
		return ""
	}
	return filepath.Join(dir, "auth.json")
}

func readCodexCLI(path string) (codexCLITokens, bool) {
	var login struct {
		Mode   string         `json:"auth_mode"`
		Tokens codexCLITokens `json:"tokens"`
	}
	if path == "" {
		return codexCLITokens{}, false
	}
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &login) != nil || login.Mode != "chatgpt" {
		return codexCLITokens{}, false
	}
	tokens := login.Tokens
	return tokens, tokens.AccessToken != "" && tokens.AccountID != "" &&
		!strings.ContainsAny(tokens.AccessToken+tokens.AccountID, " \r\n\t")
}

func HasCodexCLILogin(profile config.ProviderProfile) bool {
	_, ok := readCodexCLI(codexCLIPath(profile))
	return ok
}

func codexCLILogin(profile config.ProviderProfile) (providerio.TokenResolver, string) {
	path := codexCLIPath(profile)
	tokens, ok := readCodexCLI(path)
	if !ok {
		return nil, ""
	}
	account := tokens.AccountID
	return func(context.Context, bool) (string, string, bool, error) {
		current, ok := readCodexCLI(path)
		if !ok || current.AccountID != account {
			return "", "", false, errors.New("codex CLI login changed or expired, sign in again and reopen the profile")
		}
		return "Authorization", "Bearer " + current.AccessToken, true, nil
	}, codexCLIAccountPrefix + account
}
