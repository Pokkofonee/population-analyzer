package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/Pokkofonee/population-analyzer/analyzer"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/population"
)

const (
	appName    = "population-analyzer"
	appVersion = "1.0.0"
	variantNum = 9
	variantStr = "Населення країни"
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
	fmt.Fprintf(w, "  %s analyze --count <5-100> --subject \"<країна>\" [--seed <число>] [--population-unit thousands|persons]\n", appName)
	fmt.Fprintf(w, "  %s analyze -h\n", appName)
	fmt.Fprintf(w, "  %s help\n", appName)
	fmt.Fprintf(w, "  %s version\n", appName)
}

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		count   int
		subject string
		seed    int64
		unit    string
	)

	fs.IntVar(&count, "count", 0, "кількість значень (від 5 до 100, обов'язковий)")
	fs.StringVar(&subject, "subject", "", "назва країни (непорожній рядок, до 100 символів, обов'язковий)")
	fs.Int64Var(&seed, "seed", 0, "необов'язковий seed для відтворюваної генерації")
	fs.StringVar(&unit, "population-unit", "thousands", "одиниця виводу: thousands або persons")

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

	seenFlags := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		seenFlags[f.Name] = true
	})

	if !seenFlags["count"] {
		fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --count не вказано.")
		return 2
	}
	if !seenFlags["subject"] {
		fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --subject не вказано.")
		return 2
	}

	if err := analyzer.ValidateCount(count); err != nil {
		fmt.Fprintf(stderr, "Помилка: %v\n", err)
		return 2
	}

	validCountry, err := analyzer.ValidateCountry(subject)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка: %v\n", err)
		return 2
	}

	if unit != "thousands" && unit != "persons" {
		fmt.Fprintf(stderr, "Помилка: некоректне значення --population-unit %q (дозволено: thousands або persons).\n", unit)
		return 2
	}

	var values []int
	if seenFlags["seed"] {
		values, err = population.GenerateWithSeed(count, validCountry, seed)
	} else {
		values, err = population.Generate(count, validCountry)
	}
	if err != nil {
		fmt.Fprintf(stderr, "Помилка генерації даних: %v\n", err)
		return 1
	}

	dataset, err := analyzer.NewPopulationDataset(validCountry, values)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка валідації даних: %v\n", err)
		return 1
	}

	printResult(stdout, dataset.Analyze(), unit)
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
