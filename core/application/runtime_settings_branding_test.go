package application

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mudler/LocalAI/core/config"
)

// TestLoadRuntimeSettingsFromFile_LoadsBranding reproduces the
// "settings revert after restart" report: an admin sets a branding
// instance name + uploads a logo, the values are persisted to
// runtime_settings.json, but on the next startup loadRuntimeSettings
// FromFile() did not read those fields back so appConfig.Branding
// stayed zero and the public /api/branding endpoint fell back to
// LocalAI defaults.
func TestLoadRuntimeSettingsFromFile_LoadsBranding(t *testing.T) {
	dir := t.TempDir()
	contents := []byte(`{
        "instance_name": "Acme AI",
        "instance_tagline": "Private inference",
        "logo_file": "logo.png",
        "logo_horizontal_file": "logo_horizontal.svg",
        "favicon_file": "favicon.ico"
    }`)
	if err := os.WriteFile(filepath.Join(dir, "runtime_settings.json"), contents, 0o600); err != nil {
		t.Fatalf("write seed: %v", err)
	}

	cfg := &config.ApplicationConfig{DynamicConfigsDir: dir}
	loadRuntimeSettingsFromFile(cfg)

	want := config.BrandingConfig{
		InstanceName:       "Acme AI",
		InstanceTagline:    "Private inference",
		LogoFile:           "logo.png",
		LogoHorizontalFile: "logo_horizontal.svg",
		FaviconFile:        "favicon.ico",
	}
	if cfg.Branding != want {
		t.Errorf("loadRuntimeSettingsFromFile did not load branding fields\n got: %+v\nwant: %+v", cfg.Branding, want)
	}
}

// TestLoadRuntimeSettingsFromFile_LoadsAdjacentFields exercises the
// other classes of fields that previously silently reverted on
// restart. Each entry pairs a runtime_settings.json fragment with the
// expected ApplicationConfig state after the loader runs. A regression
// in any one of these means a UI-saved setting will not survive a
// process restart — same shape as the branding bug, different field.
//
// Where a field has a non-zero default (set by NewApplicationConfig),
// the per-case `startup` field simulates the post-AppOptions state
// the loader would observe at boot. Without that setup the "if at
// default" gate would either always pass or always fail and the test
// wouldn't reflect the real call site.
func TestLoadRuntimeSettingsFromFile_LoadsAdjacentFields(t *testing.T) {
	cases := []struct {
		name    string
		json    string
		startup *config.ApplicationConfig
		want    func(*config.ApplicationConfig) error
	}{
		{
			name: "auto_upgrade_backends",
			json: `{"auto_upgrade_backends": true}`,
			want: func(c *config.ApplicationConfig) error {
				if !c.AutoUpgradeBackends {
					return fmt.Errorf("AutoUpgradeBackends not loaded; want true")
				}
				return nil
			},
		},
		{
			name: "prefer_development_backends",
			json: `{"prefer_development_backends": true}`,
			want: func(c *config.ApplicationConfig) error {
				if !c.PreferDevelopmentBackends {
					return fmt.Errorf("PreferDevelopmentBackends not loaded; want true")
				}
				return nil
			},
		},
		{
			name: "localai_assistant_enabled=false disables the assistant",
			json: `{"localai_assistant_enabled": false}`,
			want: func(c *config.ApplicationConfig) error {
				if !c.DisableLocalAIAssistant {
					return fmt.Errorf("DisableLocalAIAssistant not flipped; want true (assistant disabled)")
				}
				return nil
			},
		},
		{
			name: "open_responses_store_ttl",
			json: `{"open_responses_store_ttl": "1h"}`,
			want: func(c *config.ApplicationConfig) error {
				if c.OpenResponsesStoreTTL != time.Hour {
					return fmt.Errorf("OpenResponsesStoreTTL=%v; want 1h", c.OpenResponsesStoreTTL)
				}
				return nil
			},
		},
		{
			name:    "agent_pool_enabled=false overrides the default-true",
			json:    `{"agent_pool_enabled": false}`,
			startup: &config.ApplicationConfig{AgentPool: config.AgentPoolConfig{Enabled: true}},
			want: func(c *config.ApplicationConfig) error {
				if c.AgentPool.Enabled {
					return fmt.Errorf("AgentPool.Enabled=true; want false")
				}
				return nil
			},
		},
		{
			name: "agent_pool_default_model",
			json: `{"agent_pool_default_model": "qwen2.5-7b"}`,
			want: func(c *config.ApplicationConfig) error {
				if c.AgentPool.DefaultModel != "qwen2.5-7b" {
					return fmt.Errorf("AgentPool.DefaultModel=%q; want qwen2.5-7b", c.AgentPool.DefaultModel)
				}
				return nil
			},
		},
		{
			name:    "agent_pool_embedding_model overrides the granite default",
			json:    `{"agent_pool_embedding_model": "all-minilm"}`,
			startup: &config.ApplicationConfig{AgentPool: config.AgentPoolConfig{EmbeddingModel: "granite-embedding-107m-multilingual"}},
			want: func(c *config.ApplicationConfig) error {
				if c.AgentPool.EmbeddingModel != "all-minilm" {
					return fmt.Errorf("AgentPool.EmbeddingModel=%q; want all-minilm", c.AgentPool.EmbeddingModel)
				}
				return nil
			},
		},
		{
			name:    "agent_pool_max_chunking_size overrides the 400 default",
			json:    `{"agent_pool_max_chunking_size": 800}`,
			startup: &config.ApplicationConfig{AgentPool: config.AgentPoolConfig{MaxChunkingSize: 400}},
			want: func(c *config.ApplicationConfig) error {
				if c.AgentPool.MaxChunkingSize != 800 {
					return fmt.Errorf("AgentPool.MaxChunkingSize=%d; want 800", c.AgentPool.MaxChunkingSize)
				}
				return nil
			},
		},
		{
			name: "agent_pool_chunk_overlap",
			json: `{"agent_pool_chunk_overlap": 50}`,
			want: func(c *config.ApplicationConfig) error {
				if c.AgentPool.ChunkOverlap != 50 {
					return fmt.Errorf("AgentPool.ChunkOverlap=%d; want 50", c.AgentPool.ChunkOverlap)
				}
				return nil
			},
		},
		{
			name: "agent_pool_enable_logs",
			json: `{"agent_pool_enable_logs": true}`,
			want: func(c *config.ApplicationConfig) error {
				if !c.AgentPool.EnableLogs {
					return fmt.Errorf("AgentPool.EnableLogs=false; want true")
				}
				return nil
			},
		},
		{
			name: "agent_pool_collection_db_path",
			json: `{"agent_pool_collection_db_path": "/var/lib/localai/collections.db"}`,
			want: func(c *config.ApplicationConfig) error {
				if c.AgentPool.CollectionDBPath != "/var/lib/localai/collections.db" {
					return fmt.Errorf("AgentPool.CollectionDBPath=%q; want /var/lib/localai/collections.db", c.AgentPool.CollectionDBPath)
				}
				return nil
			},
		},
		{
			name:    "agent_pool_vector_engine overrides the chromem default",
			json:    `{"agent_pool_vector_engine": "postgres"}`,
			startup: &config.ApplicationConfig{AgentPool: config.AgentPoolConfig{VectorEngine: "chromem"}},
			want: func(c *config.ApplicationConfig) error {
				if c.AgentPool.VectorEngine != "postgres" {
					return fmt.Errorf("AgentPool.VectorEngine=%q; want postgres", c.AgentPool.VectorEngine)
				}
				return nil
			},
		},
		{
			name: "agent_pool_database_url",
			json: `{"agent_pool_database_url": "postgres://user:pass@db:5432/localai"}`,
			want: func(c *config.ApplicationConfig) error {
				want := "postgres://user:pass@db:5432/localai"
				if c.AgentPool.DatabaseURL != want {
					return fmt.Errorf("AgentPool.DatabaseURL=%q; want %q", c.AgentPool.DatabaseURL, want)
				}
				return nil
			},
		},
		{
			name:    "agent_pool_agent_hub_url overrides the agenthub.localai.io default",
			json:    `{"agent_pool_agent_hub_url": "https://hub.acme.io"}`,
			startup: &config.ApplicationConfig{AgentPool: config.AgentPoolConfig{AgentHubURL: "https://agenthub.localai.io"}},
			want: func(c *config.ApplicationConfig) error {
				if c.AgentPool.AgentHubURL != "https://hub.acme.io" {
					return fmt.Errorf("AgentPool.AgentHubURL=%q; want https://hub.acme.io", c.AgentPool.AgentHubURL)
				}
				return nil
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "runtime_settings.json"), []byte(tc.json), 0o600); err != nil {
				t.Fatalf("seed: %v", err)
			}
			var cfg config.ApplicationConfig
			if tc.startup != nil {
				cfg = *tc.startup
			}
			cfg.DynamicConfigsDir = dir
			loadRuntimeSettingsFromFile(&cfg)
			if err := tc.want(&cfg); err != nil {
				t.Error(err)
			}
		})
	}
}
