package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Pokkofonee/population-analyzer/analyzer"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/population"
)

const (
	appName         = "population-analyzer"
	appVersion      = "1.1.0"
	variantNum      = 9
	variantStr      = "Населення країни"
	defaultInput    = "dataset.json"
	defaultTemplate = "report.tmpl.html"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "Помилка: не вказано підкоманду.")
		printHelp(stderr)
		return 2
	}

	switch args[0] {
	case "help", "-h", "--help":
		printHelp(stdout)
		return 0
	case "version":
		fmt.Fprintf(stdout, "%s v%s (варіант %d: %s)\n", appName, appVersion, variantNum, variantStr)
		return 0
	case "analyze":
		return runAnalyze(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "Помилка: невідома підкоманда %q.\n\n", args[0])
		printHelp(stderr)
		return 2
	}
}

func printHelp(w io.Writer) {
	fmt.Fprintf(w, "%s — CLI-утиліта аналізу даних (варіант %d: %s)\n", appName, variantNum, variantStr)
	fmt.Fprintln(w, "Показник: річне населення країни (тис. осіб), діапазон: 500–100000.")
	fmt.Fprintln(w, "\nВикористання:")
	fmt.Fprintf(w, "  %s analyze [--mode online] --count <5-100> --subject \"<країна>\" [--seed <число>] [--population-unit thousands|persons] [--save <файл.json>] [--report <звіт.html>]\n", appName)
	fmt.Fprintf(w, "  %s analyze --mode offline [--input <файл.json>] [--population-unit thousands|persons] [--report <звіт.html>]\n", appName)
	fmt.Fprintf(w, "  %s analyze -h\n", appName)
	fmt.Fprintf(w, "  %s help\n", appName)
	fmt.Fprintf(w, "  %s version\n", appName)
	fmt.Fprintf(w, "\nПримітка: типовий шлях для --input у режимі offline — %s.\n", defaultInput)
	fmt.Fprintln(w, "Наявні файли --save та --report не перезаписуються.")
}

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		mode     string
		count    int
		subject  string
		seed     int64
		unit     string
		savePath string
		inPath   string
		repPath  string
	)

	fs.StringVar(&mode, "mode", "online", "режим роботи: online або offline")
	fs.IntVar(&count, "count", 0, "кількість значень (5–100, обов'язковий для online)")
	fs.StringVar(&subject, "subject", "", "назва країни (до 100 символів, обов'язковий для online)")
	fs.Int64Var(&seed, "seed", 0, "необов'язковий seed для відтворюваної генерації (лише online)")
	fs.StringVar(&unit, "population-unit", "thousands", "одиниця виводу: thousands або persons")
	fs.StringVar(&savePath, "save", "", "шлях нового JSON-файла для збереження набору (лише online)")
	fs.StringVar(&inPath, "input", defaultInput, "шлях до JSON-файла (лише offline)")
	fs.StringVar(&repPath, "report", "", "шлях нового HTML-звіту")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "Помилка: зайві аргументи: %v\n", fs.Args())
		return 2
	}

	seen := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		seen[f.Name] = true
	})

	if mode != "online" && mode != "offline" {
		fmt.Fprintf(stderr, "Помилка: невідомий режим --mode %q (дозволено: online або offline).\n", mode)
		return 2
	}
	if unit != "thousands" && unit != "persons" {
		fmt.Fprintf(stderr, "Помилка: некоректне значення --population-unit %q (дозволено: thousands або persons).\n", unit)
		return 2
	}
	if seen["save"] && strings.TrimSpace(savePath) == "" {
		fmt.Fprintln(stderr, "Помилка: шлях --save не може бути порожнім.")
		return 2
	}
	if seen["input"] && strings.TrimSpace(inPath) == "" {
		fmt.Fprintln(stderr, "Помилка: шлях --input не може бути порожнім.")
		return 2
	}
	if seen["report"] && strings.TrimSpace(repPath) == "" {
		fmt.Fprintln(stderr, "Помилка: шлях --report не може бути порожнім.")
		return 2
	}

	if seen["save"] && seen["report"] {
		absSave, err1 := filepath.Abs(savePath)
		absRep, err2 := filepath.Abs(repPath)
		if err1 == nil && err2 == nil && absSave == absRep {
			fmt.Fprintln(stderr, "Помилка: шляхи --save та --report не можуть збігатися.")
			return 2
		}
	}

	var saved SavedDataset
	var err error

	if mode == "online" {
		if seen["input"] {
			fmt.Fprintln(stderr, "Помилка: прапорець --input заборонений у режимі online.")
			return 2
		}
		if !seen["count"] {
			fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --count не вказано.")
			return 2
		}
		if !seen["subject"] {
			fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --subject не вказано.")
			return 2
		}
		if err = analyzer.ValidateCount(count); err != nil {
			fmt.Fprintf(stderr, "Помилка: %v\n", err)
			return 2
		}
		validCountry, err := analyzer.ValidateCountry(subject)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка: %v\n", err)
			return 2
		}

		var values []int
		var seedPtr *int64
		if seen["seed"] {
			s := seed
			seedPtr = &s
			values, err = population.GenerateWithSeed(count, validCountry, seed)
		} else {
			values, err = population.Generate(count, validCountry)
		}
		if err != nil {
			fmt.Fprintf(stderr, "Помилка генерації даних: %v\n", err)
			return 1
		}

		saved = SavedDataset{
			SchemaVersion: schemaVersion,
			Variant:       variantNum,
			Subject:       validCountry,
			Unit:          "thousands",
			DisplayUnit:   unit,
			Source:        "generator",
			ObservedAt:    time.Now().Format(time.RFC3339),
			Seed:          seedPtr,
			Values:        values,
		}
	} else {
		// mode == "offline"
		for _, forbidden := range []string{"count", "subject", "seed", "save"} {
			if seen[forbidden] {
				fmt.Fprintf(stderr, "Помилка: прапорець --%s заборонений у режимі offline.\n", forbidden)
				return 2
			}
		}
		saved, err = loadDatasetFile(inPath)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка завантаження даних: %v\n", err)
			return 1
		}
		if !seen["population-unit"] {
			if saved.SchemaVersion == 2 && (saved.DisplayUnit == "thousands" || saved.DisplayUnit == "persons") {
				unit = saved.DisplayUnit
			} else if saved.SchemaVersion == 1 && (saved.Unit == "thousands" || saved.Unit == "persons") {
				unit = saved.Unit
			}
		}
	}

	dataset, err := analyzer.NewPopulationDataset(saved.Subject, saved.Values)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка валідації даних: %v\n", err)
		return 1
	}
	result := dataset.Analyze()

	// Готуємо обидва файли в пам'яті ДО запису на диск
	var jsonBytes []byte
	if seen["save"] {
		jsonBytes, err = marshalDataset(saved)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка підготовки JSON: %v\n", err)
			return 1
		}
	}

	var htmlBytes []byte
	if seen["report"] {
		tmplSrc, err := os.ReadFile(defaultTemplate)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка читання шаблону %q: %v\n", defaultTemplate, err)
			return 1
		}
		reportModel := buildHTMLReport(saved, result, mode, unit, time.Now())
		htmlBytes, err = renderHTMLReport(string(tmplSrc), reportModel)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка формування HTML: %v\n", err)
			return 1
		}
	}

	// Запис JSON (першим, якщо вказано обидва файли)
	if seen["save"] {
		if err := writeNewFile(savePath, jsonBytes); err != nil {
			fmt.Fprintf(stderr, "Помилка збереження JSON: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "JSON-набір збережено: %s\n", savePath)
	}

	// Запис HTML
	if seen["report"] {
		if err := writeNewFile(repPath, htmlBytes); err != nil {
			if seen["save"] {
				fmt.Fprintf(stderr, "Помилка збереження HTML (JSON %q вже створено): %v\n", savePath, err)
			} else {
				fmt.Fprintf(stderr, "Помилка збереження HTML: %v\n", err)
			}
			return 1
		}
		fmt.Fprintf(stdout, "HTML-звіт створено: %s\n", repPath)
	}

	printResult(stdout, result, unit)
	return 0
}

func printResult(w io.Writer, r analyzer.AnalysisResult, unit string) {
	multiplier := 1
	unitLabel := "тис. осіб"
	if unit == "persons" {
		multiplier = 1000
		unitLabel = "осіб"
	}

	fmt.Fprintf(w, "Населення країни %q (одиниця: %s):\n", r.Country, unitLabel)
	for i, v := range r.Values {
		fmt.Fprintf(w, "%2d. %9d %s — %s\n", i+1, v*multiplier, unitLabel, analyzer.Classify(v))
	}

	fmt.Fprintf(w, "\nСтатистика:\nКількість: %d\nСума: %d %s\nМінімум: %d %s\nМаксимум: %d %s\nСереднє: %.2f %s\n",
		r.Count,
		r.Sum*multiplier, unitLabel,
		r.Min*multiplier, unitLabel,
		r.Max*multiplier, unitLabel,
		r.Average*float64(multiplier), unitLabel,
	)

	fmt.Fprintln(w, "\nРозподіл за категоріями:")
	for _, cat := range r.Categories {
		fmt.Fprintf(w, "%s: %d (%.1f%%)\n", cat.Category, cat.Count, cat.Share)
	}

	fmt.Fprintln(w, "\nПовтори:")
	if len(r.Duplicates) == 0 {
		fmt.Fprintln(w, "Повторюваних значень не знайдено.")
	} else {
		for _, d := range r.Duplicates {
			fmt.Fprintf(w, "%d %s — %d раз(и)\n", d.Value*multiplier, unitLabel, d.Count)
		}
	}
}
