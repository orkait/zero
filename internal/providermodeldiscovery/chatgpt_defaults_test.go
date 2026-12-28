package providermodeldiscovery

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Twigpine/zero/internal/config"
)

func TestChatGPTDiscoveryUsesCurrentCompatibilityVersion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("client_version"); got != "0.180.0" || r.Header.Get("version") != got {
			t.Errorf("inconsistent Codex protocol: query %q, header %q", got, r.Header.Get("version"))
		}
		_, _ = w.Write([]byte(`{"models":[{"slug":"gpt-future-coder","context_window":272000,"max_context_window":872000},{"slug":"hidden","visibility":"hide"}]}`))
	}))
	defer server.Close()
	profile := config.ProviderProfile{
		CatalogID: "chatgpt", ProviderKind: config.ProviderKindOpenAICompatible,
		BaseURL: server.URL + "/backend-api/codex", APIKey: "test-bearer",
	}
	models, err := Discover(context.Background(), profile, Options{HTTPClient: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 1 || models[0].ID != "gpt-future-coder" {
		t.Fatalf("models = %#v, want only gpt-future-coder", models)
	}
	if got := models[0].PromptLimit(); got != 872000 {
		t.Fatalf("Codex prompt limit = %d", got)
	}
}
