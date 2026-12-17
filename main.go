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
	fmt.Fprintf(w, "  %s analyze --count <5-100> --subject \"<країна>\" [--seed <число>]\n", appName)
	fmt.Fprintf(w, "  %s analyze -h\n", appName)
	fmt.Fprintf(w, "  %s help\n", appName)
	fmt.Fprintf(w, "  %s version\n", appName)
	fmt.Fprintln(w, "\nПідкоманди:")
	fmt.Fprintln(w, "  analyze   Згенерувати та проаналізувати дані про населення")
	fmt.Fprintln(w, "  help      Показати цю довідку")
	fmt.Fprintln(w, "  version   Показати версію програми")
}

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		count   int
		subject string
		seed    int64
	)

	fs.IntVar(&count, "count", 0, "кількість значень (від 5 до 100, обов'язковий)")
	fs.StringVar(&subject, "subject", "", "назва країни (непорожній рядок, до 100 символів, обов'язковий)")
	fs.Int64Var(&seed, "seed", 0, "необов'язковий seed для відтворюваної генерації")

	fs.Usage = func() {
		fmt.Fprintf(stderr, "Використання: %s analyze --count <5-100> --subject \"<країна>\" [--seed <число>]\n\n", appName)
		fmt.Fprintln(stderr, "Прапорці:")
		fs.PrintDefaults()
	}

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

	result := dataset.Analyze()
	printResult(stdout, result)
	return 0
}

func printResult(w io.Writer, r analyzer.AnalysisResult) {
	fmt.Fprintf(w, "Населення країни %q (одиниця: тис. осіб):\n", r.Country)
	for i, v := range r.Values {
		fmt.Fprintf(w, "%2d. %6d тис. осіб — %s\n", i+1, v, analyzer.Classify(v))
	}

	fmt.Fprintln(w, "\nСтатистика:")
	fmt.Fprintf(w, "Кількість: %d\n", r.Count)
	fmt.Fprintf(w, "Сума: %d тис. осіб (технічний підрахунок)\n", r.Sum)
	fmt.Fprintf(w, "Мінімум: %d тис. осіб\n", r.Min)
	fmt.Fprintf(w, "Максимум: %d тис. осіб\n", r.Max)
	fmt.Fprintf(w, "Середнє арифметичне: %.2f тис. осіб\n", r.Average)

	fmt.Fprintln(w, "\nРозподіл за категоріями:")
	for _, cat := range r.Categories {
		fmt.Fprintf(w, "%s: %d (%.1f%%)\n", cat.Category, cat.Count, cat.Share)
	}

	fmt.Fprintln(w, "\nПовтори:")
	if len(r.Duplicates) == 0 {
		fmt.Fprintln(w, "Повторюваних значень не знайдено.")
	} else {
		for _, d := range r.Duplicates {
			fmt.Fprintf(w, "%d тис. осіб — %d раз(и)\n", d.Value, d.Count)
		}
	}
}
