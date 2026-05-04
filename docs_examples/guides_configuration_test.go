// Auto-tests for the Go snippets in
// `dagstack-plugin-system-docs/site/docs/guides/configuration.mdx`.
//
// Two Go TabItems live on the page:
//
// 1. The `StripeProvider` plugin definition that decodes its config section
//    via JSON round-trip (PluginContext.Config is map[string]any).
// 2. The "ad-hoc config in a unit test" snippet that constructs a
//    PluginContext{Config: ...} by hand and calls Setup directly.
//
// Both are runnable; the test mirrors them verbatim and exercises both the
// happy path (api_key present) and the validation failure (api_key empty).

package docs_examples_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"testing"
	"time"

	pluginsystem "go.dagstack.dev/plugin-system"
)

// --- snippet start (configuration / stripe plugin) ----------------------
// (verbatim from plugins/payment_provider/stripe/plugin.go in the docs)

// stripeConfig mirrors `Config` in the snippet — renamed to avoid clashing
// with future docs_examples snippets that define a Config type.
type stripeConfig struct {
	BaseURL       string  `json:"base_url"`
	APIKey        string  `json:"api_key"`
	WebhookSecret string  `json:"webhook_secret"`
	TimeoutS      float64 `json:"timeout_s"`
	MaxRetries    int     `json:"max_retries"`
}

type StripeProvider struct {
	cfg    stripeConfig
	client *http.Client
}

func (p *StripeProvider) Unwrap() any { return p }

func (p *StripeProvider) Setup(ctx context.Context, pluginCtx *pluginsystem.PluginContext) error {
	// PluginContext.Config is map[string]any — round-trip through JSON to decode.
	raw, err := json.Marshal(pluginCtx.Config)
	if err != nil {
		return err
	}
	cfg := stripeConfig{
		BaseURL:    "https://api.stripe.com/v1",
		TimeoutS:   30,
		MaxRetries: 3,
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return err
	}
	if cfg.APIKey == "" {
		return errors.New("payment_provider.stripe.api_key is required")
	}
	p.cfg = cfg
	p.client = &http.Client{Timeout: time.Duration(cfg.TimeoutS * float64(time.Second))}
	return nil
}

// --- snippet end --------------------------------------------------------

// TestStripeProviderAdHocConfig mirrors the "Testing with an ad-hoc config"
// Go snippet — build PluginContext directly with Config and call Setup.
func TestStripeProviderAdHocConfig(t *testing.T) {
	// --- snippet start (configuration / ad-hoc test) -------------------
	pluginCtx := &pluginsystem.PluginContext{
		Config: map[string]any{
			"api_key": "test-key",
		},
		Logger:   slog.Default(),
		Registry: pluginsystem.NewRegistry(),
	}
	p := &StripeProvider{}
	if err := p.Setup(context.Background(), pluginCtx); err != nil {
		// handle err
		t.Fatalf("Setup: %v", err)
	}
	// --- snippet end ----------------------------------------------------

	// Defaults from the Setup snippet must survive when only api_key is set.
	if p.cfg.APIKey != "test-key" {
		t.Errorf("APIKey = %q, want test-key", p.cfg.APIKey)
	}
	if p.cfg.BaseURL != "https://api.stripe.com/v1" {
		t.Errorf("BaseURL = %q, want default", p.cfg.BaseURL)
	}
	if p.cfg.TimeoutS != 30 {
		t.Errorf("TimeoutS = %v, want default 30", p.cfg.TimeoutS)
	}
	if p.cfg.MaxRetries != 3 {
		t.Errorf("MaxRetries = %d, want default 3", p.cfg.MaxRetries)
	}
	if p.client == nil {
		t.Error("client is nil — Setup must build an *http.Client")
	}
}

// TestStripeProviderMissingAPIKey exercises the validation branch in the
// snippet — Setup returns an error when api_key is empty.
func TestStripeProviderMissingAPIKey(t *testing.T) {
	pluginCtx := &pluginsystem.PluginContext{
		Config:   map[string]any{},
		Logger:   slog.Default(),
		Registry: pluginsystem.NewRegistry(),
	}
	p := &StripeProvider{}
	if err := p.Setup(context.Background(), pluginCtx); err == nil {
		t.Fatal("Setup with empty config must return an error — api_key validation guard")
	}
}
