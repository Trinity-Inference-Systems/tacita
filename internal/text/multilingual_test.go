package text

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/unicode/norm"
)

func TestMultilingualBundleIntegrity(t *testing.T) {
	b := Multilingual()
	if len(b.Languages) != 24 {
		t.Fatalf("expected 24 EU languages, got %d", len(b.Languages))
	}
	if b.SHA256 != "db65abb2e4f802cc61686d01a756685c1235831d912fa86f5b65e410b443725a" {
		t.Fatalf("canonical SHA-256 drift: got %s", b.SHA256)
	}
	for _, info := range b.Languages {
		if _, ok := b.Fillers[info.Code]; !ok {
			t.Errorf("missing fillers for %s", info.Code)
		}
		if _, ok := b.Symbols[info.Code]; !ok {
			t.Errorf("missing symbols for %s", info.Code)
		}
	}
}

func TestDetectLanguageGolden24EU(t *testing.T) {
	cases := []struct {
		text string
		want string
	}{
		{"The quick brown fox jumps over the lazy dog in London.", "en"},
		{"Für die besten Aussichten auf Hongkong sollten Sie die Insel verlassen.", "de"},
		{"Bonjour tout le monde, nous allons présenter notre nouveau projet demain.", "fr"},
		{"El informe económico de este trimestre muestra un crecimiento constante.", "es"},
		{"Questa mattina siamo andati al mercato centrale per comprare della frutta fresca.", "it"},
		{"Os investigadores portugueses apresentaram os novos resultados durante a conferência.", "pt"},
		{"De Nederlandse spoorwegen hebben vandaag een nieuwe dienstregeling aangekondigd.", "nl"},
		{"W przyszłym tygodniu odbędzie się ważne spotkanie w Warszawie.", "pl"},
		{"Сегодня утром мы обсудили все детали нового проекта на совещании.", "ru"},
		{"Сьогодні вранці ми обговорили всі деталі нового проєкту на нараді.", "uk"},
		{"Вчера вечерта се проведе среща в центъра на София с много участници.", "bg"},
		{"Včera večer jsme šli na procházku po starém městě v Praze.", "cs"},
		{"Včera večer sme išli na prechádzku po starom meste v Bratislave.", "sk"},
		{"A magyar kutatók új eredményeket mutattak be a budapesti konferencián.", "hu"},
		{"Astăzi dimineață am discutat despre proiectele noastre pentru anul viitor.", "ro"},
		{"Sutra ujutro ćemo posjetiti muzej u središtu Zagreba sa svim kolegama.", "hr"},
		{"Jutri zjutraj bomo obiskali muzej v središču Ljubljane z našimi prijatelji.", "sl"},
		{"Šodien no rīta mēs apspriedām visus svarīgākos jautājumus par projektu.", "lv"},
		{"Šiandien ryte mes aptarėme visus svarbiausius naujo projekto klausimus.", "lt"},
		{"Täna hommikul arutasime koos kõiki uue projekti olulisi üksikasju.", "et"},
		{"Tänä aamuna keskustelimme yhdessä kaikista uuden projektin tärkeistä yksityiskohdista.", "fi"},
		{"I morse diskuterade vi alla viktiga detaljer om det nya projektet tillsammans.", "sv"},
		{"I morges diskuterede vi alle de vigtige detaljer om det nye projekt sammen.", "da"},
		{"Illum filgħodu tkellimna dwar id-dettalji kollha tal-proġett il-ġdid tagħna.", "mt"},
		// NFD decomposed accents must match NFC identically!
		{norm.NFD.String("Für die besten Aussichten auf Hongkong sollten Sie die Insel verlassen."), "de"},
		{norm.NFD.String("Bonjour tout le monde, l'été à Montréal est très agréable."), "fr"},
		// Short ambiguous snippets MUST return "unknown" (never falsely trigger English fillers/ITN)
		{"um", "unknown"},
		{"er", "unknown"},
		{"ok", "unknown"},
		{"ja", "unknown"},
		{"da", "unknown"},
		{"no", "unknown"},
		{"um dois", "unknown"},
		{"er det", "unknown"},
		{"3,5 mm", "unknown"},
		{"", "unknown"},
		{"12345 67890", "unknown"},
		{"🔥 🚀", "unknown"},
		// Code-switched German/French/Russian sentences with English tech words still detect correctly!
		{"Ich habe das neue Feature heute Morgen auf GitHub gepusht und getestet.", "de"},
		{"J'ai push le nouveau PR sur GitHub ce matin avant la réunion.", "fr"},
		{"Мы задеплоили новый release на production сегодня утром.", "ru"},
		// Adversarial red-team cases: non-EU scripts, mixed CJK/Greek+Latin, ZWJ, decimal commas, short snippets
		{"si", "unknown"},
		{"oui", "unknown"},
		{"12,50 €", "unknown"},
		{"Καλημέρα κόσμε, πώς είσαι σήμερα;", "unknown"},
		{"今天天气真好，我们去公园散步吧。", "unknown"},
		{"今天天气真好 GitHub", "unknown"},
		{"مرحبا بالعالم هذا اختبار GitHub", "unknown"},
		{"Für\u200d die\u200b besten Aussichten auf Hongkong sollten Sie die Insel verlassen.", "de"},
		{string([]byte{0xff, 0xfe, 'u', 'm'}), "unknown"},
		{strings.Repeat("Für die besten Aussichten auf Hongkong sollten Sie die Insel verlassen. ", 1500), "de"},
	}

	for _, tc := range cases {
		if got := DetectLanguage(tc.text); got != tc.want {
			t.Errorf("DetectLanguage(%q) = %q, want %q", tc.text, got, tc.want)
		}
	}
}

func TestResolveLanguage(t *testing.T) {
	if got := ResolveLanguage("de-DE", "Hello world"); got != "de" {
		t.Errorf("pinned de-DE should return de, got %q", got)
	}
	if got := ResolveLanguage("auto", "The quick brown fox jumps over the lazy dog."); got != "en" {
		t.Errorf("auto EN failed: got %q", got)
	}
	if got := ResolveLanguage("", "um"); got != "unknown" {
		t.Errorf("auto short ambiguous 'um' must be unknown, got %q", got)
	}
}

func TestDetectLanguageFullFleurs19kCorpus(t *testing.T) {
	dir := "/home/waffle/foundry/tacita-lab/data/parakeet-ultra/eval-eu24-test"
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Skipf("FLEURS 19k corpus not present locally (%v)", err)
	}
	type row struct {
		Hyp string `json:"hyp"`
	}
	total, ok5, total5, unk5, nonEnToEn, nonEnTotal := 0, 0, 0, 0, 0, 0
	var elapsed time.Duration
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, "fleurs-eu-") || !strings.HasSuffix(name, "-UD-v1-GPTQ-d10-w4a16.jsonl.gz") {
			continue
		}
		lang := strings.TrimSuffix(strings.TrimPrefix(name, "fleurs-eu-"), "-UD-v1-GPTQ-d10-w4a16.jsonl.gz")
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		gz, err := gzip.NewReader(f)
		if err != nil {
			f.Close()
			t.Fatal(err)
		}
		sc := bufio.NewScanner(gz)
		sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for sc.Scan() {
			var r row
			if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
				continue
			}
			total++
			t0 := time.Now()
			pred := DetectLanguage(r.Hyp)
			elapsed += time.Since(t0)
			if len(strings.Fields(r.Hyp)) >= 5 {
				total5++
				if pred == lang {
					ok5++
				} else if pred == "unknown" {
					unk5++
				}
			}
			if lang != "en" {
				nonEnTotal++
				if pred == "en" {
					nonEnToEn++
				}
			}
		}
		gz.Close()
		f.Close()
	}
	if total < 19000 {
		t.Fatalf("expected >=19000 FLEURS rows, read %d", total)
	}
	acc := 100.0 * float64(ok5) / float64(total5)
	fpEn := 100.0 * float64(nonEnToEn) / float64(nonEnTotal)
	avgUs := float64(elapsed.Microseconds()) / float64(total)
	t.Logf("Go DetectLanguage on %d held-out FLEURS utts: >=5w acc=%.2f%% (%d/%d, unk=%d), non-EN->EN=%.3f%% (%d/%d), avg=%.1f us/utt",
		total, acc, ok5, total5, unk5, fpEn, nonEnToEn, nonEnTotal, avgUs)
	if acc < 99.0 {
		t.Errorf("Go corpus accuracy %.2f%% < 99.0%%", acc)
	}
	if fpEn > 0.05 {
		t.Errorf("Go non-EN->EN false positive %.3f%% > 0.05%%", fpEn)
	}
	if avgUs > 250.0 { // under -race overhead is ~5-10x; real non-race is <30 us
		t.Errorf("Go DetectLanguage too slow: %.1f us/utt", avgUs)
	}
}

func TestCleanupAndFlowFullFleurs19kCorpus(t *testing.T) {
	dir := "/home/waffle/foundry/tacita-lab/data/parakeet-ultra/eval-eu24-test"
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Skipf("FLEURS 19k corpus not present locally (%v)", err)
	}
	type row struct {
		Hyp string `json:"hyp"`
	}
	decCommaRe := regexp.MustCompile(`\b\d+,\d{1,2}\b`)
	total, fillerDiffs, decTotal, decCorrupted := 0, 0, 0, 0
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, "fleurs-eu-") || !strings.HasSuffix(name, "-UD-v1-GPTQ-d10-w4a16.jsonl.gz") {
			continue
		}
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		gz, err := gzip.NewReader(f)
		if err != nil {
			f.Close()
			t.Fatal(err)
		}
		sc := bufio.NewScanner(gz)
		sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for sc.Scan() {
			var r row
			if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
				continue
			}
			total++
			base := Cleanup(r.Hyp, Options{Filler: false, Lang: "auto"})
			withFillers := Cleanup(r.Hyp, Options{Filler: true, Lang: "auto"})
			// tidyAfterFillers normalizes isolated punctuation; compare letter-word tokens to catch any deleted word!
			if strings.Join(words(base), " ") != strings.Join(words(withFillers), " ") {
				fillerDiffs++
				if fillerDiffs <= 5 {
					t.Errorf("false filler word deletion in %s: base=%q vs fillers=%q", name, base, withFillers)
				}
			}
			// Check decimal commas (\d,\d{1,2}) survive PlainForLang intact!
			decs := decCommaRe.FindAllString(r.Hyp, -1)
			if len(decs) > 0 {
				flow := PlainForLang(r.Hyp, "auto")
				for _, d := range decs {
					decTotal++
					if !strings.Contains(flow, d) {
						decCorrupted++
						if decCorrupted <= 5 {
							t.Errorf("decimal comma %q corrupted in %s: raw=%q -> flow=%q", d, name, r.Hyp, flow)
						}
					}
				}
			}
		}
		gz.Close()
		f.Close()
	}
	t.Logf("Corpus cleanup/flow gate on %d EU FLEURS utts: false_filler_deletions=%d, decimal_commas_checked=%d, decimal_corruptions=%d",
		total, fillerDiffs, decTotal, decCorrupted)
	if fillerDiffs > 0 {
		t.Errorf("expected 0 false filler word deletions, got %d", fillerDiffs)
	}
	if decCorrupted > 0 {
		t.Errorf("expected 0 decimal comma corruptions, got %d", decCorrupted)
	}
}

func TestWO03AuditFixesAndRedTeam(t *testing.T) {
	// 1. UTF-8 multi-byte StripEndPhrase (accented & Cyrillic chars right before end phrase + NFD)
	if got := StripEndPhrase("Schön voice send!", "voice send"); got != "Schön" {
		t.Errorf("StripEndPhrase German umlaut: got %q", got)
	}
	if got := StripEndPhrase(norm.NFD.String("Schön voice send!"), "voice send"); got != "Schön" {
		t.Errorf("StripEndPhrase NFD umlaut: got %q", got)
	}
	if got := StripEndPhrase("Привет voice send!", "voice send"); got != "Привет" {
		t.Errorf("StripEndPhrase Cyrillic: got %q", got)
	}
	if got := StripEndPhrase("Schönvoice send!", "voice send"); got != "Schönvoice send!" {
		t.Errorf("StripEndPhrase must not split inside non-ASCII word: got %q", got)
	}

	// 2. PolishGuard & PolishKeeps on Cyrillic + accented Latin + NFD terms
	cleanedDE := "Wir fahren nach München und Łódź.\nNächster Punkt."
	polDE, ok := PolishKeeps(cleanedDE, norm.NFD.String("Wir fahren nach münchen und łódź.\nNächster Punkt."), []string{"München", "Łódź"})
	if !ok || !strings.Contains(polDE, "München") || !strings.Contains(polDE, "Łódź") {
		t.Errorf("PolishKeeps EU terms failed: ok=%v got=%q", ok, polDE)
	}
	cleanedRU := "Мы развернули Тасита сегодня."
	polRU, ok := PolishKeeps(cleanedRU, "Мы развернули тасита сегодня.", []string{"Тасита"})
	if !ok || polRU != cleanedRU {
		t.Errorf("PolishKeeps Cyrillic failed: ok=%v got=%q", ok, polRU)
	}

	// 3. Localized clipboard triggers across major EU languages
	clipCases := []struct{ lang, in, want string }{
		{"de", "Hier ist meine Zwischenablage bitte.", "Hier ist CLIP bitte."},
		{"fr", "Voici mon presse-papiers merci.", "Voici CLIP merci."},
		{"es", "Aquí tienes mi portapapeles hoy.", "Aquí tienes CLIP hoy."},
		{"ru", "Вставь мой буфер обмена сюда.", "Вставь CLIP сюда."},
		{"uk", "Додай мій буфер обміну сюди.", "Додай CLIP сюди."},
		{"pl", "Wklej mój schowek tutaj.", "CLIP tutaj."},
	}
	for _, tc := range clipCases {
		reads := 0
		got, ok := SpliceClipboardForLang(tc.in, tc.lang, func() string { reads++; return "CLIP" })
		if !ok || got != tc.want || reads != 1 {
			t.Errorf("SpliceClipboardForLang(%q, %q) = (%q, %v, reads=%d), want (%q, true, 1)",
				tc.in, tc.lang, got, ok, reads, tc.want)
		}
	}
}
