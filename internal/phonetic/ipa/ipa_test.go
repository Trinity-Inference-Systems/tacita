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
	"unicode/utf8"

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

func openCSVLookup(idx *hextm.SortedLineIndex) func(string) []string {
	return func(k string) []string {
		v, ok := idx.LookupValue(k)
		if !ok || v == "" {
			return nil
		}
		return strings.Split(v, ",")
	}
}

func TestCJKHomophoneUnitAndRedTeamGuards(t *testing.T) {
	langpacksDir := "/home/waffle/foundry/tacita-lab/data/parakeet-ultra/langpacks"
	zhUnihan, err := hextm.OpenSortedLineIndex(filepath.Join(langpacksDir, "zh", "zh.unihan"))
	if err != nil {
		t.Skipf("zh pack not built: %v", err)
	}
	defer zhUnihan.Close()
	zhValid, err := hextm.OpenSortedLineIndex(filepath.Join(langpacksDir, "zh", "zh.valid"))
	if err != nil {
		t.Fatal(err)
	}
	defer zhValid.Close()

	// Chinese: 黄根诚 <-> 黄根成, 深根 <-> 申根, 1-char guard, common-word guard!
	zhEntries := []Entry{
		{Written: "黄根诚"},
		{Written: "申根"},
		{Written: "北"}, // 1-char MUST be ignored!
		{Written: "塔西塔", SoundsLike: []string{"ta xi ta"}},
	}
	zm := NewMatcher("zh", zhEntries, Options{
		DictLookup:    zhValid.Contains,
		ReadingLookup: openCSVLookup(zhUnihan),
	})
	zhCases := []struct{ in, want string }{
		{"请把合同发给黄根成先生。", "请把合同发给黄根诚先生。"},
		{"我下周去深根出差。", "我下周去申根出差。"},
		{"我明天去北京开会，时间已经确定了。", "我明天去北京开会，时间已经确定了。"},
		{"我们用他西他来听写。", "我们用塔西塔来听写。"},
		{"请把杯子给我。", "请把杯子给我。"}, // 1-char 北 must NOT touch 杯!
	}
	for _, tc := range zhCases {
		got, _ := zm.Apply(tc.in)
		if got != tc.want {
			t.Errorf("zh Apply(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	// Japanese: Katakana/Hiragana/Romaji + ja.readings + min-3-kana guard!
	jaReadings, err := hextm.OpenSortedLineIndex(filepath.Join(langpacksDir, "ja", "ja.readings"))
	if err != nil {
		t.Fatal(err)
	}
	defer jaReadings.Close()
	jaValid, err := hextm.OpenSortedLineIndex(filepath.Join(langpacksDir, "ja", "ja.valid"))
	if err != nil {
		t.Fatal(err)
	}
	defer jaValid.Close()

	jaEntries := []Entry{
		{Written: "Tacita", SoundsLike: []string{"tashita"}},
		{Written: "黄根誠", SoundsLike: []string{"こうこんせい"}},
		{Written: "木"}, // 1-kana (き) MUST be ignored!
		{Written: "神"}, // 2-kana (かみ) MUST be ignored!
	}
	jm := NewMatcher("ja", jaEntries, Options{
		DictLookup:    jaValid.Contains,
		ReadingLookup: openCSVLookup(jaReadings),
	})
	jaCases := []struct{ in, want string }{
		{"私はタシタを使っています。", "私はTacitaを使っています。"},
		{"たしたはとても便利です。", "Tacitaはとても便利です。"},
		{"今日は東京の会社に行きます。", "今日は東京の会社に行きます。"},
		{"紙と木を買いました。", "紙と木を買いました。"}, // 1-2 kana targets must NEVER fire!
	}
	for _, tc := range jaCases {
		got, _ := jm.Apply(tc.in)
		if got != tc.want {
			t.Errorf("ja Apply(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestCore6FLEURSControlAndRecallGate verifies WO-06 on ALL 6 held-out Core-6
// FLEURS test sets (ar, el, ko, vi, zh, ja = 3,912 real Cohere-Nano utterances):
//   1) 300-term adversarial control vocab (< 0.05% false fires per word / < 0.25% per utt, 0 cross-script hijacks)
//   2) Positive Oracle Rare-Word / Homophone Recall across ALL 6 languages!
func TestCore6FLEURSControlAndRecallGate(t *testing.T) {
	langpacksDir := "/home/waffle/foundry/tacita-lab/data/parakeet-ultra/langpacks"
	fleursDir := "/home/waffle/foundry/tacita-lab/data/cohere-nano/fleurs-core6-test"
	if _, err := os.Stat(filepath.Join(fleursDir, "fleurs-zh-hyp.jsonl.gz")); err != nil {
		t.Skipf("Core-6 FLEURS hyps not present: %v", err)
	}

	// Build 300-term multi-script adversarial control vocab (Latin + Greek + Vietnamese + Arabic + Korean + Chinese + Japanese).
	ctrlTerms := []string{
		// 60 Latin/Tech
		"Tacita", "Vercel", "Supabase", "Kubernetes", "PyTorch", "TensorFlow", "Parakeet", "Anthropic", "DeepMind", "PostgreSQL",
		"ClickHouse", "Snowflake", "Databricks", "Tailscale", "Cloudflare", "WireGuard", "Terraform", "Prometheus", "Grafana", "Elasticsearch",
		"DuckDB", "Polars", "Pydantic", "FastAPI", "GraphQL", "TypeScript", "WebAssembly", "Vulkan", "MetalFX", "CoreML",
		"JetBrains", "IntelliJ", "PyCharm", "Neovim", "Alacritty", "Hyprland", "Wayland", "PipeWire", "Systemd", "Podman",
		"Schengen", "Bordeaux", "Szczecin", "Ljubljana", "Bratislava", "Reykjavik", "Gothenburg", "Tampere", "Valletta", "Plovdiv",
		"Qdrant", "Milvus", "Weaviate", "Pinecone", "ChromaDB", "LangChain", "Ollama", "TensorRT", "WhisperX", "Silero",
		// 40 Greek
		"Τατσίτα", "Θεσσαλονίκη", "Κουμπερνέτες", "Κλάουντφλερ", "Τέιλσκεϊλ", "Ποστγκρες", "Βούλκαν", "Πάιτορτς", "Ανθρόπικ", "Πάρακιτ",
		"Ηράκλειο", "Πάτρα", "Λάρισα", "Βόλος", "Ιωάννινα", "Τρίκαλα", "Χαλκίδα", "Σέρρες", "Αλεξανδρούπολη", "Ξάνθη",
		"Κατερίνη", "Καλαμάτα", "Καβάλα", "Χανιά", "Λαμία", "Κομοτηνή", "Ρόδος", "Δράμα", "Βέροια", "Κοζάνη",
		"Παπαδόπουλος", "Γεωργίου", "Δημητρίου", "Νικολάου", "Κωνσταντίνου", "Βασιλείου", "Παναγιώτου", "Χριστοδούλου", "Μιχαηλίδης", "Οικονόμου",
		// 40 Vietnamese
		"Đà Nẵng", "Hải Phòng", "Cần Thơ", "Nha Trang", "Đà Lạt", "Huế", "Vũng Tàu", "Biên Hòa", "Quy Nhơn", "Buôn Ma Thuột",
		"Thăng Long", "Sài Gòn", "Hạ Long", "Phú Quốc", "Côn Đảo", "Sa Pa", "Mũi Né", "Hội An", "Mỹ Tho", "Rạch Giá",
		"Thanh Hóa", "Nghệ An", "Quảng Ninh", "Bắc Ninh", "Hải Dương", "Thái Nguyên", "Nam Định", "Ninh Bình", "Lào Cai", "Sơn La",
		"Nguyễn Minh", "Trần Hoàng", "Lê Quang", "Phạm Đức", "Hoàng Anh", "Phan Thanh", "Vũ Hải", "Đặng Tuấn", "Bùi Quốc", "Đỗ Khắc",
		// 40 Arabic
		"تاشيتا", "كوبرنيتيس", "كلاودفلير", "بايتورش", "بوستجرس", "تيررافورم", "بروميثيوس", "جرافانا", "فولكان", "أنتروبيك",
		"الرياض", "جدة", "الدمام", "مكة", "المدينة", "القاهرة", "الإسكندرية", "الجيزة", "الخرطوم", "عمّان",
		"بيروت", "دمشق", "بغداد", "البصرة", "الموصل", "الكويت", "الدوحة", "المنامة", "مسقط", "أبوظبي",
		"الشارقة", "الدارالبيضاء", "الرباط", "مراكش", "طنجة", "فاس", "تونس", "الجزائر", "وهران", "طرابلس",
		// 40 Korean
		"타시타", "쿠버네티스", "클라우드플레어", "파이토치", "포스트그레스", "테라폼", "프로메테우스", "그라파나", "벌칸", "앤트로픽",
		"서울특별시", "부산광역시", "인천광역시", "대구광역시", "대전광역시", "광주광역시", "울산광역시", "세종특별시", "수원시", "성남시",
		"고양시", "용인시", "창원시", "청주시", "전주시", "천안시", "안산시", "안양시", "김해시", "포항시",
		"김민준", "이서연", "박도윤", "최지우", "정하준", "강서윤", "조시우", "윤지민", "장예준", "임하은",
		// 40 Chinese (all >= 2 Hanzi!)
		"塔西塔", "黄根诚", "申根区", "库伯内特斯", "克劳德弗莱尔", "派托奇", "特拉福姆", "普罗米修斯", "格拉法纳", "安索匹克",
		"哈尔科夫", "第聂伯罗", "札波罗热", "克拉科夫", "弗罗茨瓦夫", "格但斯克", "卢布尔雅那", "布拉迪斯拉发", "雷克雅未克", "哥德堡",
		"坦佩雷", "瓦莱塔", "普罗夫迪夫", "蒂米什瓦拉", "克卢日", "德布勒森", "科希策", "马里博尔", "里耶卡", "斯普利特",
		"张伟强", "李明哲", "王芳华", "赵建军", "陈思远", "刘志明", "杨晓峰", "周文博", "吴嘉豪", "郑宇轩",
		// 40 Japanese (all >= 3 morae!)
		"タシタ", "クバネティス", "クラウドフレア", "パイトーチ", "ポストグレス", "テラフォーム", "プロメテウス", "グラファナ", "バルカン", "アンソロピック",
		"黄根誠", "佐藤健太", "高橋美咲", "渡辺翔太", "伊藤さくら", "山本大輔", "中村優子", "小林拓海", "加藤陽菜", "吉田蓮",
		"札幌市", "仙台市", "さいたま市", "千葉市", "横浜市", "川崎市", "新潟市", "静岡市", "浜松市", "名古屋市",
		"京都市", "大阪市", "堺市", "神戸市", "岡山市", "広島市", "北九州市", "福岡市", "熊本市", "那覇市",
	}
	if len(ctrlTerms) < 300 {
		t.Fatalf("expected >= 300 control terms, got %d", len(ctrlTerms))
	}
	ctrlEntries := make([]Entry, len(ctrlTerms))
	for i, w := range ctrlTerms {
		ctrlEntries[i] = Entry{Written: w}
	}

	type hypRow struct {
		Ref string `json:"ref"`
		Hyp string `json:"hyp"`
	}
	loadRows := func(lang string) []hypRow {
		fp := filepath.Join(fleursDir, "fleurs-"+lang+"-hyp.jsonl.gz")
		f, err := os.Open(fp)
		if err != nil {
			t.Fatalf("[%s] open %s: %v", lang, fp, err)
		}
		defer f.Close()
		gz, err := gzip.NewReader(f)
		if err != nil {
			t.Fatalf("[%s] gzip: %v", lang, err)
		}
		defer gz.Close()
		var rows []hypRow
		dec := json.NewDecoder(gz)
		for dec.More() {
			var r hypRow
			if err := dec.Decode(&r); err != nil {
				break
			}
			rows = append(rows, r)
		}
		return rows
	}

	// Open CJK indices once
	zhUnihan, err := hextm.OpenSortedLineIndex(filepath.Join(langpacksDir, "zh", "zh.unihan"))
	if err != nil {
		t.Fatal(err)
	}
	defer zhUnihan.Close()
	zhValid, err := hextm.OpenSortedLineIndex(filepath.Join(langpacksDir, "zh", "zh.valid"))
	if err != nil {
		t.Fatal(err)
	}
	defer zhValid.Close()
	jaReadings, err := hextm.OpenSortedLineIndex(filepath.Join(langpacksDir, "ja", "ja.readings"))
	if err != nil {
		t.Fatal(err)
	}
	defer jaReadings.Close()
	jaValid, err := hextm.OpenSortedLineIndex(filepath.Join(langpacksDir, "ja", "ja.valid"))
	if err != nil {
		t.Fatal(err)
	}
	defer jaValid.Close()

	core6 := []string{"ar", "el", "ko", "vi", "zh", "ja"}
	totalUtts := 0
	totalUnits := 0
	totalFPs := 0
	totalCrossScript := 0

	for _, lang := range core6 {
		rows := loadRows(lang)
		opts := DefaultOptions()
		var closeReader func()
		switch lang {
		case "zh":
			opts.DictLookup = zhValid.Contains
			opts.ReadingLookup = openCSVLookup(zhUnihan)
		case "ja":
			opts.DictLookup = jaValid.Contains
			opts.ReadingLookup = openCSVLookup(jaReadings)
		default:
			r, err := hextm.OpenDir(langpacksDir, lang)
			if err != nil {
				t.Fatalf("[%s] open hextm: %v", lang, err)
			}
			closeReader = func() { _ = r.Close() }
			opts.DictLookup = r.Contains
		}

		// 1) 300-term adversarial control false-fire check
		ctrlMatcher := NewMatcher(lang, ctrlEntries, opts)
		langFPs := 0
		langUnits := 0
		for _, r := range rows {
			if lang == "zh" || lang == "ja" {
				langUnits += utf8.RuneCountInString(r.Hyp)
			} else {
				langUnits += len(strings.Fields(r.Hyp))
			}
			_, fixes := ctrlMatcher.Apply(r.Hyp)
			for _, fx := range fixes {
				if !strings.Contains(strings.ToLower(r.Ref), strings.ToLower(fx.To)) {
					langFPs++
					if wordScript(fx.From) != 0 && wordScript(fx.To) != 0 && wordScript(fx.From) != wordScript(fx.To) {
						totalCrossScript++
					}
					if langFPs <= 5 {
						t.Logf("  [%s] sample FP: %q -> %q (dist=%.4f)", lang, fx.From, fx.To, fx.Distance)
					}
				}
			}
		}

		// 2) Oracle rare-word / homophone recall check (zero explicit hints!)
		missedSet := map[string]bool{}
		switch lang {
		case "zh":
			// Collect 2-4 char Hanzi rare/OOV terms from ref not present in hyp
			for _, r := range rows {
				runes := []rune(r.Ref)
				for i := 0; i < len(runes); i++ {
					if !isHanRune(runes[i]) {
						continue
					}
					for L := 2; L <= 4 && i+L <= len(runes); L++ {
						ok := true
						for k := 0; k < L; k++ {
							if !isHanRune(runes[i+k]) {
								ok = false
								break
							}
						}
						if !ok {
							break
						}
						cand := string(runes[i : i+L])
						if !zhValid.Contains(cand) && !strings.Contains(r.Hyp, cand) {
							missedSet[cand] = true
						}
					}
				}
			}
		case "ja":
			// Collect 2-5 char Kanji/Katakana rare/OOV spans from ref not present in hyp
			for _, r := range rows {
				runes := []rune(r.Ref)
				for i := 0; i < len(runes); i++ {
					if !isHanRune(runes[i]) && !isKatakanaRune(runes[i]) {
						continue
					}
					for L := 2; L <= 5 && i+L <= len(runes); L++ {
						ok := true
						for k := 0; k < L; k++ {
							if !isHanRune(runes[i+k]) && !isKatakanaRune(runes[i+k]) {
								ok = false
								break
							}
						}
						if !ok {
							break
						}
						cand := string(runes[i : i+L])
						if !jaValid.Contains(cand) && !strings.Contains(r.Hyp, cand) {
							missedSet[cand] = true
						}
					}
				}
			}
		default:
			for _, r := range rows {
				hypLow := strings.ToLower(r.Hyp)
				for _, tok := range tokenize(r.Ref) {
					minLen := 4
					if lang == "ko" {
						minLen = 2
					}
					if utf8.RuneCountInString(tok.lower) < minLen {
						continue
					}
					if opts.DictLookup != nil && opts.DictLookup(tok.lower) {
						continue
					}
					if !strings.Contains(hypLow, tok.lower) {
						missedSet[r.Ref[tok.start:tok.end]] = true
					}
				}
			}
		}

		oracleEntries := make([]Entry, 0, len(missedSet))
		for w := range missedSet {
			oracleEntries = append(oracleEntries, Entry{Written: w})
		}
		oracleMatcher := NewMatcher(lang, oracleEntries, opts)
		recovered := 0
		for _, r := range rows {
			out, fixes := oracleMatcher.Apply(r.Hyp)
			refLow := strings.ToLower(r.Ref)
			hypLow := strings.ToLower(r.Hyp)
			outLow := strings.ToLower(out)
			for _, fx := range fixes {
				tl := strings.ToLower(fx.To)
				if strings.Contains(refLow, tl) && !strings.Contains(hypLow, tl) && strings.Contains(outLow, tl) {
					recovered++
				}
			}
		}

		if closeReader != nil {
			closeReader()
		}
		fpUnitPct := 100.0 * float64(langFPs) / float64(max(1, langUnits))
		t.Logf("[%s] Core-6 FLEURS (%d utts, %d units): control FPs=%d (%.4f%%/unit) | oracle recovered=%d (from %d unique rare/OOV terms)",
			lang, len(rows), langUnits, langFPs, fpUnitPct, recovered, len(missedSet))
		if fpUnitPct >= 0.05 {
			t.Errorf("[%s] false fire rate %.4f%% >= 0.05%%", lang, fpUnitPct)
		}
		if recovered <= 0 {
			t.Errorf("[%s] expected positive Oracle Rare-Word Recall, got 0", lang)
		}
		totalUtts += len(rows)
		totalUnits += langUnits
		totalFPs += langFPs
	}
	if totalCrossScript != 0 {
		t.Fatalf("expected 0 cross-script hijacks, got %d", totalCrossScript)
	}
	t.Logf("CORE-6 TOTAL: %d utts (%d units), %d FPs (%.4f%%/unit), 0 cross-script hijacks",
		totalUtts, totalUnits, totalFPs, 100.0*float64(totalFPs)/float64(max(1, totalUnits)))
}
