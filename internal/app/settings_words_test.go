package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitlab.com/integral-inference/dictatr/internal/config"
)

func isolate(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("DICTATR_CONFIG", "")
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "AppData", "Local"))
	return home
}

func mapRequest(t *testing.T, a *App, method, kind, body string) (int, map[string]any) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/maps/{kind}", a.apiGetMap)
	mux.HandleFunc("PUT /api/maps/{kind}", a.apiPutMap)
	r := httptest.NewRequest(method, "/api/maps/"+kind, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	var out map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out
}

func TestWordsMapIsSavedToTheWordsFile(t *testing.T) {
	isolate(t)
	a := &App{}
	cfg := config.Default()
	a.conf.Store(cfg)

	code, out := mapRequest(t, a, "GET", "words", "")
	if code != 200 || len(out["entries"].(map[string]any)) != 0 {
		t.Fatalf("empty words: %d %v", code, out)
	}
	code, out = mapRequest(t, a, "PUT", "words", `{" Dictatr ": "dictator", "Kubernetes": "", "  ": "x"}`)
	if code != 200 {
		t.Fatalf("put: %d %v", code, out)
	}
	data, err := os.ReadFile(cfg.WordsPath())
	if err != nil {
		t.Fatal(err)
	}
	var saved map[string]string
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if len(saved) != 2 || saved["Dictatr"] != "dictator" || saved["Kubernetes"] != "" {
		t.Fatalf("words.json = %s", data)
	}
	if info, _ := os.Stat(cfg.WordsPath()); info.Mode().Perm() != 0o600 {
		t.Errorf("words.json mode %v", info.Mode().Perm())
	}
	_, out = mapRequest(t, a, "GET", "words", "")
	if got := out["entries"].(map[string]any); got["Dictatr"] != "dictator" {
		t.Fatalf("reload: %v", got)
	}
	if code, _ := mapRequest(t, a, "GET", "nope", ""); code != http.StatusNotFound {
		t.Fatalf("unknown kind: %d", code)
	}
}

func TestVocabularyMapReportsEntriesThatNeverApply(t *testing.T) {
	isolate(t)
	a := &App{}
	a.conf.Store(config.Default())
	_, out := mapRequest(t, a, "PUT", "vocabulary", `{"kubernetees": "Kubernetes", "Kubernetees": "K8s", "--": "x"}`)
	if w, _ := out["warnings"].([]any); len(w) != 2 {
		t.Fatalf("put warnings %v", out["warnings"])
	}
	_, out = mapRequest(t, a, "GET", "vocabulary", "")
	if w, _ := out["warnings"].([]any); len(w) != 2 {
		t.Fatalf("get warnings %v", out["warnings"])
	}
	_, out = mapRequest(t, a, "GET", "words", "")
	if _, ok := out["warnings"]; ok {
		t.Fatalf("words carry vocabulary warnings: %v", out)
	}
}

func TestNewDictationOptionsReachSettingsAndSave(t *testing.T) {
	isolate(t)
	m := configMap(config.Default())
	polish := m["polish"].(map[string]any)
	dict := m["dictation"].(map[string]any)
	if polish["phonetic"] != true || polish["commands"] != false || dict["save_audio"] != false {
		t.Fatalf("defaults: polish %v dictation %v", polish, dict)
	}
	cfg, err := config.Update("", config.Updates{
		"polish":    {"phonetic": false, "commands": true},
		"dictation": {"save_audio": true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Polish.Phonetic || !cfg.Polish.Commands || !cfg.Dictation.SaveAudio {
		t.Fatalf("saved %+v %+v", cfg.Polish, cfg.Dictation)
	}
	m = configMap(cfg)
	if m["polish"].(map[string]any)["commands"] != true || m["dictation"].(map[string]any)["save_audio"] != true {
		t.Fatalf("settings view %v", m)
	}
}
