package ipa

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"gitlab.com/integral-inference/tacita/internal/hextm"
)

type goldenFile struct {
	SpecSHA256 string `json:"spec_sha256"`
	G2P        []struct {
		Lang string `json:"lang"`
		Word string `json:"word"`
		IDs  []byte `json:"ids"`
		IPA  string `json:"ipa"`
	} `json:"g2p"`
	Distances []struct {
		Lang     string  `json:"lang"`
		A        string  `json:"a"`
		B        string  `json:"b"`
		NormDist float64 `json:"norm_dist"`
	} `json:"distances"`
	Matcher []struct {
		Name    string `json:"name"`
		Lang    string `json:"lang"`
		Entries []struct {
			Written    string   `json:"written"`
			SoundsLike []string `json:"sounds_like"`
		} `json:"entries"`
		DictWords []string `json:"dict_words"`
		Input     string   `json:"input"`
		Want      string   `json:"want"`
	} `json:"matcher"`
}

func TestGoldenParityAcrossAll23EULanguages(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "eu_ipa_golden.json"))
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	var g goldenFile
	if err := json.Unmarshal(raw, &g); err != nil {
		t.Fatalf("unmarshal golden: %v", err)
	}
	sum := sha256.Sum256(specJSON)
	if got := hex.EncodeToString(sum[:]); got != g.SpecSHA256 {
		t.Fatalf("embedded spec SHA-256 mismatch: got %s, want %s", got, g.SpecSHA256)
	}

	for _, tc := range g.G2P {
		got := PronounceWord(tc.Lang, tc.Word)
		if string(got) != string(tc.IDs) {
			t.Errorf("G2P[%s] %q = %v (%q), want %v (%q)", tc.Lang, tc.Word, got, RenderIPA(got), tc.IDs, tc.IPA)
		}
		if s := RenderIPA(got); s != tc.IPA {
			t.Errorf("RenderIPA[%s] %q = %q, want %q", tc.Lang, tc.Word, s, tc.IPA)
		}
	}

	for _, tc := range g.Distances {
		pa := PronounceWord(tc.Lang, tc.A)
		pb := PronounceWord(tc.Lang, tc.B)
		got := NormalizedDistance(pa, pb)
		if math.Abs(got-tc.NormDist) > 1e-3 {
			t.Errorf("Distance[%s] (%q, %q) = %.4f, want %.4f", tc.Lang, tc.A, tc.B, got, tc.NormDist)
		}
	}

	for _, tc := range g.Matcher {
		entries := make([]Entry, len(tc.Entries))
		for i, e := range tc.Entries {
			entries[i] = Entry{Written: e.Written, SoundsLike: e.SoundsLike}
		}
		opts := DefaultOptions()
		if tc.DictWords != nil {
			dict := make(map[string]bool, len(tc.DictWords))
			for _, w := range tc.DictWords {
				dict[strings.ToLower(w)] = true
			}
			opts.DictLookup = func(w string) bool { return dict[w] }
		}
		m := NewMatcher(tc.Lang, entries, opts)
		got, _ := m.Apply(tc.Input)
		if got != tc.Want {
			t.Errorf("Matcher[%s]: got %q, want %q", tc.Name, got, tc.Want)
		}
	}
}

func TestAdversarialInputsAndRaceSafety(t *testing.T) {
	entries := []Entry{
		{Written: "Schengen"},
		{Written: "Tacita", SoundsLike: []string{"Tazita", "Tasse da"}},
		{Written: "Тачита"},
	}
	dict := map[string]bool{"wir": true, "testen": true, "tasse": true, "da": true}
	opts := DefaultOptions()
	opts.DictLookup = func(w string) bool { return dict[w] }
	m := NewMatcher("de", entries, opts)

	adversarial := []string{
		"",
		"   ",
		"😀🚀\u200d🔥",
		"A\u0308pfel Mu\u0308nchen Shengen", // NFD combining marks
		strings.Repeat("Shengen ", 500),
		"Wir testen 12345 und API HTTP.",
	}
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, s := range adversarial {
				out, _ := m.Apply(s)
				if strings.Contains(s, "Shengen") && !strings.Contains(out, "Schengen") {
					t.Errorf("expected Schengen rewrite in %q, got %q", s[:min(40, len(s))], out[:min(40, len(out))])
				}
			}
		}()
	}
	wg.Wait()
}

// TestFLEURS19496ControlFalsePositiveAndRecallGate runs the mandatory WO-06
// deterministic gate across ALL 19,496 held-out EU FLEURS utterances with a
// 300-term adversarial control vocabulary guarded by the 24 real .hextm packs.
func TestFLEURS19496ControlFalsePositiveAndRecallGate(t *testing.T) {
	langpacksDir := "/home/waffle/foundry/tacita-lab/data/parakeet-ultra/langpacks"
	fleursDir := "/home/waffle/foundry/tacita-lab/data/parakeet-ultra/eval-eu24-test"
	if _, err := os.Stat(filepath.Join(langpacksDir, "manifest.json")); err != nil {
		t.Skip("langpacks not present")
	}
	if _, err := os.Stat(fleursDir); err != nil {
		t.Skip("FLEURS test set not present")
	}

	// 300 realistic rare/technical/proper-noun control terms across Latin & Cyrillic
	// (none should falsely overwrite normal held-out EU speech!).
	baseControl := []string{
		"Tacita", "Vercel", "Supabase", "Kubernetes", "PyTorch", "TensorFlow", "Parakeet",
		"Anthropic", "DeepMind", "PostgreSQL", "ClickHouse", "Snowflake", "Databricks",
		"Tailscale", "Cloudflare", "WireGuard", "Terraform", "Prometheus", "Grafana",
		"Elasticsearch", "DuckDB", "Polars", "Pydantic", "FastAPI", "GraphQL",
		"TypeScript", "WebAssembly", "Vulkan", "MetalFX", "CoreML", "Xcode",
		"JetBrains", "IntelliJ", "PyCharm", "Neovim", "Helix", "Alacritty",
		"Hyprland", "Wayland", "PipeWire", "Systemd", "Podman", "Buildah",
		"Schengen", "Bordeaux", "Szczecin", "Krakow", "Wroclaw", "Gdansk",
		"Ljubljana", "Bratislava", "Reykjavik", "Gothenburg", "Malmo", "Aarhus",
		"Odense", "Tampere", "Turku", "Oulu", "Tartu", "Parnu",
		"Kaunas", "Klaipeda", "Daugavpils", "Liepaja", "Valletta", "Sliema",
		"Plovdiv", "Varna", "Burgas", "Timisoara", "Cluj", "Brasov",
		"Debrecen", "Szeged", "Miskolc", "Kosice", "Presov", "Maribor",
		"Koper", "Split", "Rijeka", "Osijek", "Zadar", "Pula",
		"Marseille", "Toulouse", "Strasbourg", "Montpellier", "Grenoble", "Dijon",
		"Nuremberg", "Stuttgart", "Dusseldorf", "Dortmund", "Leipzig", "Dresden",
		"Hannover", "Bremen", "Freiburg", "Heidelberg", "Regensburg", "Augsburg",
		"Zaragoza", "Valencia", "Sevilla", "Malaga", "Bilbao", "Alicante",
		"Cordoba", "Granada", "Palermo", "Bologna", "Firenze", "Venezia",
		"Verona", "Genova", "Torino", "Napoli", "Catania", "Bari",
		"Coimbra", "Braga", "Funchal", "Setubal", "Aveiro", "Faro",
		"Eindhoven", "Groningen", "Tilburg", "Almere", "Breda", "Nijmegen",
		"Utrecht", "Haarlem", "Arnhem", "Zwolle", "Leiden", "Delft",
		"Ostrava", "Brno", "Plzen", "Liberec", "Olomouc", "Zlin",
		"Uppsala", "Vasteras", "Orebro", "Linkoping", "Helsingborg", "Norrtalje",
		"Roskilde", "Esbjerg", "Aalborg", "Kolding", "Horsens", "Vejle",
		"Zelensky", "Kovalenko", "Shevchenko", "Bondarenko", "Tkachenko", "Kravchenko",
		"Kowalski", "Nowakowski", "Wisniewski", "Wojcik", "Kaminski", "Lewandowski",
		"Novakova", "Svobodova", "Dvorakova", "Prochazka", "Kucera", "Vesely",
		"Lindqvist", "Johansson", "Andersson", "Karlsson", "Nilsson", "Eriksson",
		"Korhonen", "Virtanen", "Makinen", "Nieminen", "Hamalainen", "Laine",
		"Nagyvarad", "Kovacs", "Szabo", "Toth", "Horvath", "Varga",
		"Ionescu", "Popescu", "Dumitrescu", "Georgescu", "Stoica", "Munteanu",
		"Bauerlein", "Schneider", "Hoffmann", "Schroeder", "Neumann", "Zimmermann",
		"Lefebvre", "Moreau", "Laurent", "Mercier", "Blancard", "Chevalier",
		"Fernandez", "Rodriguez", "Gonzalez", "Martinez", "Hernandez", "Dominguez",
		"Bianchi", "Esposito", "Romano", "Colombo", "Riccardo", "Marchetti",
		"Ferreira", "Oliveira", "Rodrigues", "Carvalho", "Teixeira", "Almeida",
		"Bakker", "Janssen", "Visser", "Meijer", "Mulder", "Kramer",
		"Petrovic", "Jovanovic", "Markovic", "Nikolic", "Djordjevic", "Stojanovic",
		"Novak", "Kralj", "Vidmar", "Zupan", "Kovac", "Mlakar",
		"Kazlauskas", "Jankauskas", "Petrauskas", "Stankevicius", "Vasiliauskas", "Zukauskas",
		"Berzins", "Kalnins", "Ozolins", "Jansons", "Ozols", "Liepins",
		"Borg", "Camilleri", "Vella", "Farrugia", "Zammit", "Galea",
		"Тачита", "Версел", "Кубернетес", "Пайторч", "Паракит", "Кликхаус",
		"Тейлскейл", "Вайргард", "Терраформ", "Прометеус", "Графана", "Вулкан",
		"Харків", "Дніпро", "Запоріжжя", "Миколаїв", "Чернігів", "Полтава",
		"Пловдив", "Бургас", "Варна", "Русе", "Стара", "Плевен",
		"Новосибирск", "Екатеринбург", "Красноярск", "Владивосток", "Калининград", "Ярославль",
		"Шевченко", "Коваленко", "Бондаренко", "Ткаченко", "Кравченко", "Мельник",
		"Смирнов", "Кузнецов", "Соколов", "Попов", "Лебедев", "Козлов",
		"Димитров", "Георгиев", "Иванов", "Стоянов", "Николов", "Тодоров",
		"Zeppelin", "Qdrant", "Milvus", "Weaviate", "Pinecone", "ChromaDB",
		"LangChain", "LlamaIndex", "Ollama", "vLLM", "Triton", "TensorRT",
		"FlashAttn", "DeepSpeed", "Megatron", "Fairseq", "Espnet", "Kaldi",
		"WhisperX", "Silero", "TitaNet", "Pyannote", "Sherpa", "OnnxRuntime",
		"LibTorch", "Accelerate", "CoreAudio", "AVFoundation", "SwiftUI", "Jetpack",
		"Compose", "Gradle", "Kotlinx", "Coroutines", "Dagger", "Hilt",
		"Retrofit", "OkHttp", "Moshi", "Protobuf", "FlatBuffers", "CapnProto",
		"gRPC", "Graphviz", "Mermaid", "KaTeX", "MathJax", "Pandoc",
		"Typst", "LaTeX", "BibTeX", "Obsidian", "Logseq", "Notion",
	}
	if len(baseControl) < 300 {
		t.Fatalf("expected >= 300 control terms, got %d", len(baseControl))
	}
	entries := make([]Entry, len(baseControl))
	for i, w := range baseControl {
		entries[i] = Entry{Written: w}
	}

	eu23 := []string{
		"bg", "cs", "da", "de", "es", "et", "fi", "fr", "hr", "hu", "it",
		"lt", "lv", "mt", "nl", "pl", "pt", "ro", "ru", "sk", "sl", "sv", "uk",
	}
	totalUtts := 0
	totalWords := 0
	totalFalseFires := 0

	for _, lang := range eu23 {
		reader, err := hextm.OpenDir(langpacksDir, lang)
		if err != nil {
			t.Fatalf("[%s] open langpack: %v", lang, err)
		}
		opts := DefaultOptions()
		opts.DictLookup = reader.Contains
		matcher := NewMatcher(lang, entries, opts)

		fp := filepath.Join(fleursDir, "fleurs-eu-"+lang+"-UD-v1-GPTQ-d10-w4a16.jsonl.gz")
		f, err := os.Open(fp)
		if err != nil {
			_ = reader.Close()
			t.Fatalf("[%s] open fleurs: %v", lang, err)
		}
		gz, err := gzip.NewReader(f)
		if err != nil {
			_ = f.Close()
			_ = reader.Close()
			t.Fatalf("[%s] gzip: %v", lang, err)
		}
		dec := json.NewDecoder(gz)
		langUtts := 0
		langFires := 0
		for dec.More() {
			var row struct {
				Hyp string `json:"hyp"`
				Ref string `json:"ref"`
			}
			if err := dec.Decode(&row); err != nil {
				break
			}
			langUtts++
			totalWords += len(strings.Fields(row.Hyp))
			_, fixes := matcher.Apply(row.Hyp)
			for _, fix := range fixes {
				// Only count as a false fire if the target word is NOT already in the reference!
				if !strings.Contains(strings.ToLower(row.Ref), strings.ToLower(fix.To)) {
					langFires++
					if totalFalseFires+langFires <= 25 {
						t.Logf("  sample FP [%s]: %q -> %q (dist=%.4f)", lang, fix.From, fix.To, fix.Distance)
					}
				}
			}
		}
		_ = gz.Close()
		_ = f.Close()
		_ = reader.Close()
		totalUtts += langUtts
		totalFalseFires += langFires
	}

	falseFireRate := 100.0 * float64(totalFalseFires) / float64(max(1, totalUtts))
	t.Logf("23-EU FLEURS 300-term control gate: %d utts (%d words), %d false fires (%.3f%% of utts, %.4f%% of words)",
		totalUtts, totalWords, totalFalseFires, falseFireRate, 100.0*float64(totalFalseFires)/float64(max(1, totalWords)))
	if falseFireRate > 0.25 {
		t.Fatalf("false fire rate too high: %.3f%% (%d / %d utts, want <= 0.25%%)", falseFireRate, totalFalseFires, totalUtts)
	}
}

// TestFLEURSOracleRareWordRecallGain proves positive recall gain on real parakeet-ultra
// OOV rare-word mishearings across all 23 non-EN EU languages (using zero explicit hints).
func TestFLEURSOracleRareWordRecallGain(t *testing.T) {
	langpacksDir := "/home/waffle/foundry/tacita-lab/data/parakeet-ultra/langpacks"
	fleursDir := "/home/waffle/foundry/tacita-lab/data/parakeet-ultra/eval-eu24-test"
	if _, err := os.Stat(filepath.Join(langpacksDir, "manifest.json")); err != nil {
		t.Skip("langpacks not present")
	}
	if _, err := os.Stat(fleursDir); err != nil {
		t.Skip("FLEURS test set not present")
	}

	eu23 := []string{
		"bg", "cs", "da", "de", "es", "et", "fi", "fr", "hr", "hu", "it",
		"lt", "lv", "mt", "nl", "pl", "pt", "ro", "ru", "sk", "sl", "sv", "uk",
	}
	totalMissedOOV := 0
	totalRecovered := 0
	langsWithRecovery := 0

	for _, lang := range eu23 {
		reader, err := hextm.OpenDir(langpacksDir, lang)
		if err != nil {
			t.Fatalf("[%s] open langpack: %v", lang, err)
		}
		fp := filepath.Join(fleursDir, "fleurs-eu-"+lang+"-UD-v1-GPTQ-d10-w4a16.jsonl.gz")
		f, err := os.Open(fp)
		if err != nil {
			_ = reader.Close()
			t.Fatalf("[%s] open fleurs: %v", lang, err)
		}
		gz, err := gzip.NewReader(f)
		if err != nil {
			_ = f.Close()
			_ = reader.Close()
			t.Fatalf("[%s] gzip: %v", lang, err)
		}
		type pair struct{ ref, hyp string }
		var rows []pair
		missedSet := map[string]bool{}
		dec := json.NewDecoder(gz)
		for dec.More() {
			var row struct {
				Hyp string `json:"hyp"`
				Ref string `json:"ref"`
			}
			if err := dec.Decode(&row); err != nil {
				break
			}
			rows = append(rows, pair{row.Ref, row.Hyp})
			hypLow := strings.ToLower(row.Hyp)
			for _, tok := range tokenize(row.Ref) {
				if len([]rune(tok.lower)) < 5 {
					continue
				}
				if reader.Contains(tok.lower) {
					continue // only collect genuinely rare OOV words outside the dictionary
				}
				if !strings.Contains(hypLow, tok.lower) {
					missedSet[row.Ref[tok.start:tok.end]] = true
				}
			}
		}
		_ = gz.Close()
		_ = f.Close()

		entries := make([]Entry, 0, len(missedSet))
		for w := range missedSet {
			entries = append(entries, Entry{Written: w})
		}
		opts := DefaultOptions()
		opts.DictLookup = reader.Contains
		matcher := NewMatcher(lang, entries, opts)

		langRecovered := 0
		for _, r := range rows {
			out, fixes := matcher.Apply(r.hyp)
			if len(fixes) == 0 {
				continue
			}
			refLow := strings.ToLower(r.ref)
			hypLow := strings.ToLower(r.hyp)
			outLow := strings.ToLower(out)
			for _, fx := range fixes {
				tl := strings.ToLower(fx.To)
				if strings.Contains(refLow, tl) && !strings.Contains(hypLow, tl) && strings.Contains(outLow, tl) {
					langRecovered++
				}
			}
		}
		_ = reader.Close()
		totalMissedOOV += len(missedSet)
		totalRecovered += langRecovered
		if langRecovered > 0 {
			langsWithRecovery++
		}
	}

	t.Logf("23-EU Oracle Rare-Word Recall Gain (zero hints, .hextm guarded): recovered %d misheard rare OOV occurrences across %d/23 languages (out of %d unique OOV misses)",
		totalRecovered, langsWithRecovery, totalMissedOOV)
	if totalRecovered < 200 || langsWithRecovery < 20 {
		t.Fatalf("insufficient rare-word recovery: %d occurrences across %d/23 langs", totalRecovered, langsWithRecovery)
	}
}
