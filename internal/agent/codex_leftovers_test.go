package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/edit"
)

// Uninstalling takes magpie's dead addresses out of Codex's config even
// where no Disconnect could name them (#3866): the marks magpie keeps its
// writes by are gone (magpie's folder deleted by hand, a fresh install
// beside an old config, a magpie from before the marks), so Codex reads as
// not connected, and the base URL at magpie's gateway sends every turn to
// a port nothing answers any more. Codex's own model and provider stay,
// and so does magpie's provider table, whose threads name it.
func TestCodexLeftoversGoAtUninstallWithoutTheMarks(t *testing.T) {
	home, read := codexHome(t, `{"tokens":{"access_token":"x","id_token":"x.e30.x"}}`,
		"model = \"gpt-5.4\"\nopenai_base_url = \""+codexGatewayURL()+"\"\n\n"+
			"[model_providers.magpie]\nname = \"magpie\"\nbase_url = \""+codexGatewayURL()+"\"\nwire_api = \"responses\"\n")
	cx := codex(home)
	if cx.Wired() {
		t.Fatalf("read as connected with no marks of magpie's:\n%s", read())
	}
	took, err := TakeCodexLeftovers()
	if err != nil || !took {
		t.Fatalf("took %v, err %v", took, err)
	}
	cfg := read()
	if strings.Contains(cfg, "openai_base_url") {
		t.Fatalf("magpie's base URL left for a gateway that is gone:\n%s", cfg)
	}
	if !strings.Contains(cfg, `model = "gpt-5.4"`) || strings.Contains(cfg, "model_provider =") || strings.Contains(cfg, "model_catalog_json") {
		t.Fatalf("Codex's own pick disturbed:\n%s", cfg)
	}
	if !strings.Contains(cfg, "[model_providers.magpie]") {
		t.Fatal("magpie's provider table taken: threads started on it name it")
	}
	// nothing of magpie's the second time
	if took, err := TakeCodexLeftovers(); err != nil || took {
		t.Fatalf("took again: %v, %v", took, err)
	}
}

// magpie its provider with the marks gone: the pick and the name of
// magpie's model list go with it, or Codex is left on a provider of a dead
// gateway (and loading no config at all once its list file is gone).
func TestCodexProviderLeftoversGoAtUninstallWithoutTheMarks(t *testing.T) {
	home, read := codexHome(t, "",
		"model = \"gpt-5.4\"\nmodel_provider = \"magpie\"\nopenai_base_url = \""+codexGatewayURL()+"\"\n\n"+
			"[model_providers.magpie]\nname = \"magpie\"\nbase_url = \""+codexGatewayURL()+"\"\nwire_api = \"responses\"\n\n[projects.\"/x\"]\ntrust_level = \"trusted\"\n")
	path := filepath.Join(home, ".codex", "config.toml")
	// the list magpie wrote for its provider, named as Codex reads it
	if err := edit.SetTOMLTop(path, edit.KV{Path: "model_catalog_json", Value: filepath.Join(home, ".codex", "magpie-models.json")}); err != nil {
		t.Fatal(err)
	}
	cx := codex(home)
	if cx.Wired() {
		t.Fatalf("read as connected with no marks of magpie's:\n%s", read())
	}
	if took, err := TakeCodexLeftovers(); err != nil || !took {
		t.Fatalf("took %v, err %v", took, err)
	}
	cfg := read()
	if strings.Contains(cfg, "openai_base_url") || strings.Contains(cfg, `model_provider = "magpie"`) || strings.Contains(cfg, "model_catalog_json") {
		t.Fatalf("magpie's provider pick left:\n%s", cfg)
	}
	if !strings.Contains(cfg, `model = "gpt-5.4"`) || !strings.Contains(cfg, `trust_level = "trusted"`) {
		t.Fatalf("Codex's own keys disturbed:\n%s", cfg)
	}
}

// The user's own addresses stay, and nothing of theirs is taken.
func TestCodexLeftoversLeaveTheUsersOwn(t *testing.T) {
	const config = "model = \"gpt-5.4\"\nopenai_base_url = \"https://api.openai.com/v1\"\nmodel_provider = \"mine\"\n\n" +
		"[model_providers.mine]\nname = \"mine\"\nbase_url = \"https://mine.example/v1\"\n"
	_, read := codexHome(t, "", config)
	if took, err := TakeCodexLeftovers(); err != nil || took {
		t.Fatalf("took %v, err %v", took, err)
	}
	if cfg := read(); cfg != config {
		t.Fatalf("the user's own config changed:\n%s", cfg)
	}
}

// A desktop model catalog left behind beside a ChatGPT sign-in (or a dangling
// model_catalog_json naming magpie's catalog after its file or base URL is
// already gone) must also be removed at uninstall when the marks are gone,
// otherwise Codex keeps showing dead magpie models or refuses to load
// config.toml ("No such file or directory (os error 2)"). A catalog of the
// user's own stays untouched.
func TestCodexCatalogLeftoversGoAtUninstallWithoutTheMarks(t *testing.T) {
	t.Run("beside_with_desktop_catalog_file", func(t *testing.T) {
		home, read := codexHome(t, `{"tokens":{"access_token":"x","id_token":"x.e30.x"}}`,
			"model = \"gpt-5.4\"\nopenai_base_url = \""+codexGatewayURL()+"\"\n\n"+
				"[model_providers.magpie]\nname = \"magpie\"\nbase_url = \""+codexGatewayURL()+"\"\nwire_api = \"responses\"\n")
		dir := filepath.Join(home, ".codex")
		desk := filepath.Join(dir, "magpie-desktop-models.json")
		if err := os.WriteFile(desk, []byte(`{"models":[]}`), 0o600); err != nil {
			t.Fatal(err)
		}
		// Single-quoted literal string as Codex Desktop rewrites config.toml.
		cfgPath := filepath.Join(dir, "config.toml")
		if err := os.WriteFile(cfgPath, []byte("model = 'gpt-5.4'\nmodel_catalog_json = '"+desk+"'\nopenai_base_url = '"+codexGatewayURL()+"'\n\n"+
			"[model_providers.magpie]\nname = 'magpie'\nbase_url = '"+codexGatewayURL()+"'\nwire_api = 'responses'\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if codex(home).Wired() {
			t.Fatalf("read as connected with no marks of magpie's:\n%s", read())
		}
		if took, err := TakeCodexLeftovers(); err != nil || !took {
			t.Fatalf("took %v, err %v", took, err)
		}
		cfg := read()
		if strings.Contains(cfg, "openai_base_url") || strings.Contains(cfg, "model_catalog_json") {
			t.Fatalf("magpie's base URL or desktop catalog left:\n%s", cfg)
		}
		if _, err := os.Stat(desk); !os.IsNotExist(err) {
			t.Fatalf("magpie's desktop catalog file still on disk: %v", err)
		}
		if !strings.Contains(cfg, "model = 'gpt-5.4'") || !strings.Contains(cfg, "[model_providers.magpie]") {
			t.Fatalf("Codex's own keys or provider table disturbed:\n%s", cfg)
		}
		if took, err := TakeCodexLeftovers(); err != nil || took {
			t.Fatalf("took again: %v, %v", took, err)
		}
	})

	t.Run("dangling_missing_desktop_catalog", func(t *testing.T) {
		home, read := codexHome(t, `{"tokens":{"access_token":"x","id_token":"x.e30.x"}}`, "model = \"gpt-5.4\"\n")
		dir := filepath.Join(home, ".codex")
		desk := filepath.Join(dir, "magpie-desktop-models.json")
		cfgPath := filepath.Join(dir, "config.toml")
		if err := os.WriteFile(cfgPath, []byte("model = 'gpt-5.4'\nmodel_catalog_json = '"+desk+"'\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if took, err := TakeCodexLeftovers(); err != nil || !took {
			t.Fatalf("took %v, err %v", took, err)
		}
		cfg := read()
		if strings.Contains(cfg, "model_catalog_json") {
			t.Fatalf("dangling desktop catalog key left:\n%s", cfg)
		}
		if !strings.Contains(cfg, "model = 'gpt-5.4'") {
			t.Fatalf("Codex's own model disturbed:\n%s", cfg)
		}
		if took, err := TakeCodexLeftovers(); err != nil || took {
			t.Fatalf("took again: %v, %v", took, err)
		}
	})

	t.Run("dangling_missing_provider_catalog", func(t *testing.T) {
		home, read := codexHome(t, "", "model = \"gpt-5.4\"\n")
		dir := filepath.Join(home, ".codex")
		cat := filepath.Join(dir, "magpie-models.json")
		cfgPath := filepath.Join(dir, "config.toml")
		if err := os.WriteFile(cfgPath, []byte("model = 'gpt-5.4'\nmodel_catalog_json = '"+cat+"'\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if took, err := TakeCodexLeftovers(); err != nil || !took {
			t.Fatalf("took %v, err %v", took, err)
		}
		cfg := read()
		if strings.Contains(cfg, "model_catalog_json") {
			t.Fatalf("dangling provider catalog key left:\n%s", cfg)
		}
		if !strings.Contains(cfg, "model = 'gpt-5.4'") {
			t.Fatalf("Codex's own model disturbed:\n%s", cfg)
		}
		if took, err := TakeCodexLeftovers(); err != nil || took {
			t.Fatalf("took again: %v, %v", took, err)
		}
	})

	t.Run("keeps_users_own_catalog", func(t *testing.T) {
		home, read := codexHome(t, `{"tokens":{"access_token":"x","id_token":"x.e30.x"}}`,
			"model = \"gpt-5.4\"\nopenai_base_url = \""+codexGatewayURL()+"\"\nmodel_catalog_json = \"mine.json\"\n")
		mine := filepath.Join(home, ".codex", "mine.json")
		if err := os.WriteFile(mine, []byte(`{"models":[]}`), 0o600); err != nil {
			t.Fatal(err)
		}
		if took, err := TakeCodexLeftovers(); err != nil || !took {
			t.Fatalf("took %v, err %v", took, err)
		}
		cfg := read()
		if strings.Contains(cfg, "openai_base_url") {
			t.Fatalf("magpie's base URL left:\n%s", cfg)
		}
		if !strings.Contains(cfg, `model_catalog_json = "mine.json"`) {
			t.Fatalf("the user's own catalog key was removed:\n%s", cfg)
		}
		if _, err := os.Stat(mine); err != nil {
			t.Fatalf("the user's own catalog file was disturbed: %v", err)
		}
		if took, err := TakeCodexLeftovers(); err != nil || took {
			t.Fatalf("took again: %v, %v", took, err)
		}
	})
}
