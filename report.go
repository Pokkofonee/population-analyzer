package main

import (
	"bytes"
	"fmt"
	"html/template"
	"time"

	"github.com/Pokkofonee/population-analyzer/analyzer"
)

type ReportValueRow struct {
	Number   int
	Value    int
	Unit     string
	Category string
}

type ReportDuplicateRow struct {
	Value int
	Count int
}

type HTMLReport struct {
	Title       string
	VariantNum  int
	VariantName string
	Subject     string
	Source      string
	RunMode     string
	ObservedAt  string
	GeneratedAt string
	UnitLabel   string
	Count       int
	Sum         int
	Min         int
	Max         int
	Average     float64
	Values      []ReportValueRow
	Categories  []analyzer.CategoryStat
	Duplicates  []ReportDuplicateRow
}

func buildHTMLReport(meta SavedDataset, res analyzer.AnalysisResult, runMode, unit string, now time.Time) HTMLReport {
	multiplier := 1
	unitLabel := "тис. осіб"
	if unit == "persons" {
		multiplier = 1000
		unitLabel = "осіб"
	}

	rows := make([]ReportValueRow, len(res.Values))
	for i, v := range res.Values {
		rows[i] = ReportValueRow{
			Number:   i + 1,
			Value:    v * multiplier,
			Unit:     unitLabel,
			Category: string(analyzer.Classify(v)),
		}
	}

	dups := make([]ReportDuplicateRow, len(res.Duplicates))
	for i, d := range res.Duplicates {
		dups[i] = ReportDuplicateRow{
			Value: d.Value * multiplier,
			Count: d.Count,
		}
	}

	return HTMLReport{
		Title:       fmt.Sprintf("Звіт: населення країни %s", res.Country),
		VariantNum:  variantNum,
		VariantName: variantStr,
		Subject:     res.Country,
		Source:      meta.Source,
		RunMode:     runMode,
		ObservedAt:  meta.ObservedAt,
		GeneratedAt: now.UTC().Format(time.RFC3339),
		UnitLabel:   unitLabel,
		Count:       res.Count,
		Sum:         res.Sum * multiplier,
		Min:         res.Min * multiplier,
		Max:         res.Max * multiplier,
		Average:     res.Average * float64(multiplier),
		Values:      rows,
		Categories:  res.Categories,
		Duplicates:  dups,
	}
}

func renderHTMLReport(tmplSource string, report HTMLReport) ([]byte, error) {
	tmpl, err := template.New("report").Option("missingkey=error").Parse(tmplSource)
	if err != nil {
		return nil, fmt.Errorf("розбір шаблону: %w", err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, report); err != nil {
		return nil, fmt.Errorf("виконання шаблону: %w", err)
	}
	return buf.Bytes(), nil
}
