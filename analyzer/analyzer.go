package analyzer

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

const (
	MinCount         = 5
	MaxCount         = 100
	MinPopulation    = 500
	MaxPopulation    = 100000
	MaxSubjectLength = 100
)

type Category string

const (
	CategorySmall     Category = "мала країна"
	CategoryMedium    Category = "середня країна"
	CategoryLarge     Category = "велика країна"
	CategoryVeryLarge Category = "дуже велика країна"
)

var OrderedCategories = []Category{
	CategorySmall,
	CategoryMedium,
	CategoryLarge,
	CategoryVeryLarge,
}

type CategoryStat struct {
	Category Category
	Count    int
	Share    float64
}

type DuplicateEntry struct {
	Value int
	Count int
}

type PopulationDataset struct {
	country string
	values  []int
}

type AnalysisResult struct {
	Country    string
	Values     []int
	Count      int
	Sum        int
	Min        int
	Max        int
	Average    float64
	Categories []CategoryStat
	Duplicates []DuplicateEntry
}

func ValidateCount(count int) error {
	if count < MinCount || count > MaxCount {
		return fmt.Errorf("кількість значень має бути від %d до %d (отримано %d)", MinCount, MaxCount, count)
	}
	return nil
}

func ValidateCountry(country string) (string, error) {
	trimmed := strings.TrimSpace(country)
	if trimmed == "" {
		return "", errors.New("назва країни не може бути порожньою")
	}
	if len([]rune(trimmed)) > MaxSubjectLength {
		return "", fmt.Errorf("назва країни не може перевищувати %d символів", MaxSubjectLength)
	}
	return trimmed, nil
}

func Classify(value int) Category {
	switch {
	case value <= 5000:
		return CategorySmall
	case value <= 25000:
		return CategoryMedium
	case value <= 60000:
		return CategoryLarge
	default:
		return CategoryVeryLarge
	}
}

func NewPopulationDataset(country string, values []int) (PopulationDataset, error) {
	validCountry, err := ValidateCountry(country)
	if err != nil {
		return PopulationDataset{}, err
	}
	if err := ValidateCount(len(values)); err != nil {
		return PopulationDataset{}, err
	}
	copied := make([]int, len(values))
	for i, v := range values {
		if v < MinPopulation || v > MaxPopulation {
			return PopulationDataset{}, fmt.Errorf("значення %d поза допустимим діапазоном %d–%d тис. осіб", v, MinPopulation, MaxPopulation)
		}
		copied[i] = v
	}
	return PopulationDataset{
		country: validCountry,
		values:  copied,
	}, nil
}

func (d PopulationDataset) Analyze() AnalysisResult {
	sum := 0
	minVal, maxVal := d.values[0], d.values[0]
	catCounts := make(map[Category]int, len(OrderedCategories))
	freq := make(map[int]int, len(d.values))

	for _, v := range d.values {
		sum += v
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
		catCounts[Classify(v)]++
		freq[v]++
	}

	categories := make([]CategoryStat, len(OrderedCategories))
	total := len(d.values)
	for i, cat := range OrderedCategories {
		cnt := catCounts[cat]
		categories[i] = CategoryStat{
			Category: cat,
			Count:    cnt,
			Share:    float64(cnt) / float64(total) * 100.0,
		}
	}

	duplicates := make([]DuplicateEntry, 0)
	for val, cnt := range freq {
		if cnt > 1 {
			duplicates = append(duplicates, DuplicateEntry{Value: val, Count: cnt})
		}
	}
	sort.Slice(duplicates, func(i, j int) bool {
		return duplicates[i].Value < duplicates[j].Value
	})

	valuesCopy := make([]int, len(d.values))
	copy(valuesCopy, d.values)

	return AnalysisResult{
		Country:    d.country,
		Values:     valuesCopy,
		Count:      total,
		Sum:        sum,
		Min:        minVal,
		Max:        maxVal,
		Average:    float64(sum) / float64(total),
		Categories: categories,
		Duplicates: duplicates,
	}
}
