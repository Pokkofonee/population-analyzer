package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Pokkofonee/population-analyzer/analyzer"
)

func sampleSavedDataset() SavedDataset {
	s := int64(42)
	return SavedDataset{
		SchemaVersion: schemaVersion,
		Variant:       variantNum,
		Subject:       "Ukraine",
		Unit:          "thousands",
		DisplayUnit:   "thousands",
		Source:        "generator",
		ObservedAt:    "2026-12-19T10:00:00+02:00",
		Seed:          &s,
		Values:        []int{3500, 12000, 42000, 42000, 91500},
	}
}

func TestSaveAndLoadDatasetRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "dataset.json")
	orig := sampleSavedDataset()
	orig.DisplayUnit = "persons"

	raw, err := marshalDataset(orig)
	if err != nil {
		t.Fatalf("marshalDataset: %v", err)
	}
	if err := writeNewFile(path, raw); err != nil {
		t.Fatalf("writeNewFile: %v", err)
	}

	loaded, err := loadDatasetFile(path)
	if err != nil {
		t.Fatalf("loadDatasetFile: %v", err)
	}
	if loaded.Subject != orig.Subject || loaded.ObservedAt != orig.ObservedAt || len(loaded.Values) != len(orig.Values) {
		t.Fatalf("дані не збігаються: %+v vs %+v", loaded, orig)
	}
	if loaded.SchemaVersion != 2 || loaded.Unit != "thousands" || loaded.DisplayUnit != "persons" {
		t.Fatalf("одиниці/схема не збігаються: schema=%d unit=%q displayUnit=%q", loaded.SchemaVersion, loaded.Unit, loaded.DisplayUnit)
	}
	for i := range orig.Values {
		if loaded.Values[i] != orig.Values[i] {
			t.Fatalf("порядок/значення[%d]: отримано %d, очікувалось %d", i, loaded.Values[i], orig.Values[i])
		}
	}
	if loaded.Seed == nil || *loaded.Seed != 42 {
		t.Fatalf("seed не збережено: %v", loaded.Seed)
	}
}

func TestLoadDatasetInvalidCases(t *testing.T) {
	validBytes, err := marshalDataset(sampleSavedDataset())
	if err != nil {
		t.Fatal(err)
	}
	valid := string(validBytes)

	cases := map[string]string{
		"empty":                  "",
		"broken json":            "{",
		"null":                   "null",
		"second doc":             valid + " {}",
		"trailing text":          valid + " extra",
		"unknown field":          strings.Replace(valid, `"subject":`, `"extraField": 1, "subject":`, 1),
		"wrong version":          strings.Replace(valid, `"schemaVersion": 2`, `"schemaVersion": 99`, 1),
		"wrong variant":          strings.Replace(valid, `"variant": 9`, `"variant": 1`, 1),
		"bad source":             strings.Replace(valid, `"generator"`, `"manual"`, 1),
		"bad time":               strings.Replace(valid, `"2026-12-19T10:00:00+02:00"`, `"yesterday"`, 1),
		"v2 unit persons":        strings.Replace(valid, `"unit": "thousands"`, `"unit": "persons"`, 1),
		"v2 missing displayUnit": strings.Replace(valid, `  "displayUnit": "thousands",`+"\n", "", 1),
		"v2 bad displayUnit":     strings.Replace(valid, `"displayUnit": "thousands"`, `"displayUnit": "millions"`, 1),
		"v1 with displayUnit":    strings.Replace(valid, `"schemaVersion": 2`, `"schemaVersion": 1`, 1),
		"too few values":         strings.Replace(valid, "3500,\n    12000,\n    42000,\n    42000,\n    91500", "1000,\n    2000", 1),
		"out of range":           strings.Replace(valid, "3500", "499", 1),
		"too large 1 MiB":        strings.Repeat(" ", maxInputBytes+1),
	}

	for name, payload := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := loadDataset(strings.NewReader(payload)); err == nil {
				t.Fatalf("очікувалась помилка для кейсу %q, але отримано nil", name)
			}
		})
	}
}

func TestHTMLReportEscapingAndContent(t *testing.T) {
	meta := sampleSavedDataset()
	meta.Subject = `<script>document.title='НЕБЕЗПЕЧНО'</script> & <b>Тест</b>`

	ds, err := analyzer.NewPopulationDataset(meta.Subject, meta.Values)
	if err != nil {
		t.Fatalf("NewPopulationDataset: %v", err)
	}
	res := ds.Analyze()

	tmpl, err := os.ReadFile(defaultTemplate)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", defaultTemplate, err)
	}

	now := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	report := buildHTMLReport(meta, res, "offline", "thousands", now)
	html, err := renderHTMLReport(string(tmpl), report)
	if err != nil {
		t.Fatalf("renderHTMLReport: %v", err)
	}

	if bytes.Contains(html, []byte(`<script>document.title='НЕБЕЗПЕЧНО'</script>`)) {
		t.Fatal("недовірений скрипт не екрановано в HTML")
	}
	for _, want := range []string{"&lt;script&gt;", "&lt;b&gt;Тест&lt;/b&gt;", "&amp;", "191000", "42000"} {
		if !bytes.Contains(html, []byte(want)) {
			t.Errorf("в HTML відсутній очікуваний фрагмент %q", want)
		}
	}
}

func TestBrokenTemplateAndNoOverwrite(t *testing.T) {
	dir := t.TempDir()
	outPath := filepath.Join(dir, "existing.html")
	if err := writeNewFile(outPath, []byte("old-content")); err != nil {
		t.Fatal(err)
	}
	if err := writeNewFile(outPath, []byte("new-content")); err == nil {
		t.Fatal("очікувалась відмова від перезапису наявного файла")
	}
	got, err := os.ReadFile(outPath)
	if err != nil || string(got) != "old-content" {
		t.Fatalf("наявний файл пошкоджено: %q, err=%v", got, err)
	}

	meta := sampleSavedDataset()
	ds, _ := analyzer.NewPopulationDataset(meta.Subject, meta.Values)
	report := buildHTMLReport(meta, ds.Analyze(), "offline", "thousands", time.Now())

	for _, badTmpl := range []string{"{{", "{{.UnknownField}}"} {
		if _, err := renderHTMLReport(badTmpl, report); err == nil {
			t.Fatalf("очікувалась помилка для пошкодженого шаблону %q", badTmpl)
		}
	}
}

func TestCLIFlagValidation(t *testing.T) {
	var out, errBuf bytes.Buffer

	cases := [][]string{
		{"analyze", "--mode", "unknown"},
		{"analyze", "--mode", "online", "--count", "5", "--subject", "Ukraine", "--input", "dataset.json"},
		{"analyze", "--mode", "offline", "--count", "5"},
		{"analyze", "--mode", "offline", "--subject", "Ukraine"},
		{"analyze", "--mode", "offline", "--seed", "42"},
		{"analyze", "--mode", "offline", "--save", "out.json"},
		{"analyze", "--mode", "online", "--count", "5", "--subject", "Ukraine", "--save", "same.txt", "--report", "same.txt"},
		{"analyze", "--mode", "offline", "--input", ""},
	}

	for _, args := range cases {
		out.Reset()
		errBuf.Reset()
		if code := run(args, &out, &errBuf); code != 2 {
			t.Errorf("для args=%v очікувався код 2, отримано %d (stderr=%s)", args, code, errBuf.String())
		}
	}
}
