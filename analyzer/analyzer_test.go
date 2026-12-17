package analyzer

import (
	"math"
	"reflect"
	"testing"
)

func TestAnalyzeStaticDatasets(t *testing.T) {
	tests := []struct {
		name           string
		country        string
		values         []int
		wantSum        int
		wantMin        int
		wantMax        int
		wantAvg        float64
		wantCategories []int // кількість у порядку: мала, середня, велика, дуже велика
		wantDuplicates []DuplicateEntry
	}{
		{
			name:           "контрольний приклад без повторів",
			country:        "Ukraine",
			values:         []int{1000, 5000, 5001, 25000, 25001},
			wantSum:        61002,
			wantMin:        1000,
			wantMax:        25001,
			wantAvg:        12200.40,
			wantCategories: []int{2, 2, 1, 0},
			wantDuplicates: []DuplicateEntry{},
		},
		{
			name:           "граничні значення всіх категорій",
			country:        "Poland",
			values:         []int{500, 5000, 5001, 25000, 25001, 60000, 60001, 100000},
			wantSum:        280503,
			wantMin:        500,
			wantMax:        100000,
			wantAvg:        35062.875,
			wantCategories: []int{2, 2, 2, 2},
			wantDuplicates: []DuplicateEntry{},
		},
		{
			name:           "набір із повторами",
			country:        "Ukraine",
			values:         []int{5000, 10000, 5000, 30000, 10000, 10000},
			wantSum:        70000,
			wantMin:        5000,
			wantMax:        30000,
			wantAvg:        70000.0 / 6.0,
			wantCategories: []int{2, 3, 1, 0},
			wantDuplicates: []DuplicateEntry{
				{Value: 5000, Count: 2},
				{Value: 10000, Count: 3},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ds, err := NewPopulationDataset(tc.country, tc.values)
			if err != nil {
				t.Fatalf("несподівана помилка конструктора: %v", err)
			}

			got := ds.Analyze()

			if got.Sum != tc.wantSum {
				t.Errorf("Sum: очікувалося %d, отримано %d", tc.wantSum, got.Sum)
			}
			if got.Min != tc.wantMin {
				t.Errorf("Min: очікувалося %d, отримано %d", tc.wantMin, got.Min)
			}
			if got.Max != tc.wantMax {
				t.Errorf("Max: очікувалося %d, отримано %d", tc.wantMax, got.Max)
			}
			if math.Abs(got.Average-tc.wantAvg) > 1e-6 {
				t.Errorf("Average: очікувалося %.6f, отримано %.6f", tc.wantAvg, got.Average)
			}

			gotCatCounts := make([]int, len(got.Categories))
			for i, c := range got.Categories {
				gotCatCounts[i] = c.Count
			}
			if !reflect.DeepEqual(gotCatCounts, tc.wantCategories) {
				t.Errorf("Categories: очікувалося %v, отримано %v", tc.wantCategories, gotCatCounts)
			}

			if !reflect.DeepEqual(got.Duplicates, tc.wantDuplicates) {
				t.Errorf("Duplicates: очікувалося %v, отримано %v", tc.wantDuplicates, got.Duplicates)
			}
		})
	}
}

func TestNewPopulationDatasetErrors(t *testing.T) {
	tests := []struct {
		name    string
		country string
		values  []int
	}{
		{"порожня назва країни", "   ", []int{1000, 2000, 3000, 4000, 5000}},
		{"порожній зріз", "Ukraine", []int{}},
		{"замало значень (4)", "Ukraine", []int{1000, 2000, 3000, 4000}},
		{"значення менше 500", "Ukraine", []int{499, 2000, 3000, 4000, 5000}},
		{"значення більше 100000", "Ukraine", []int{1000, 2000, 3000, 4000, 100001}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewPopulationDataset(tc.country, tc.values); err == nil {
				t.Fatalf("очікувалася помилка для випадку %q, але повернуто nil", tc.name)
			}
		})
	}
}
