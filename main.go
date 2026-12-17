package main

import (
	"fmt"
	"sort"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/population"
)

const (
	minCount = 5
	maxCount = 100
	minValue = 500
	maxValue = 100000
)

func main() {
	fmt.Println("Лабораторна робота № 2 — варіант 9: Населення країни")
	fmt.Println("Показник: населення за рік, тисяч осіб; діапазон: 500–100000 тис. осіб.")
	fmt.Printf("Введіть кількість значень (%d–%d): ", minCount, maxCount)

	var count int
	if _, err := fmt.Scan(&count); err != nil {
		fmt.Println("Помилка: кількість має бути цілим числом.")
		return
	}
	if count < minCount || count > maxCount {
		fmt.Printf("Помилка: введіть число від %d до %d.\n", minCount, maxCount)
		return
	}

	fmt.Print("Введіть країну (наприклад, Ukraine): ")
	var country string
	if _, err := fmt.Scan(&country); err != nil {
		fmt.Println("Не вдалося прочитати назву країни.")
		return
	}

	values, err := population.Generate(count, country)
	if err != nil {
		fmt.Println("Помилка генерації:", err)
		return
	}
	if len(values) != count {
		fmt.Printf("Помилка генератора: очікували %d значень, отримали %d.\n", count, len(values))
		return
	}

	categoryNames := []string{"мала країна", "середня країна", "велика країна", "дуже велика країна"}
	categoryCounts := make(map[string]int)

	var sum int
	minimum, maximum := values[0], values[0]
	fmt.Printf("\nНаселення країни %q (одиниця: тисяч осіб):\n", country)
	for i, value := range values {
		if value < minValue || value > maxValue {
			fmt.Printf("Помилка: значення %d поза діапазоном %d–%d.\n", value, minValue, maxValue)
			return
		}
		sum += value
		if value < minimum {
			minimum = value
		}
		if value > maximum {
			maximum = value
		}
		category := "дуже велика країна"
		switch {
		case value <= 5000:
			category = "мала країна"
		case value <= 25000:
			category = "середня країна"
		case value <= 60000:
			category = "велика країна"
		}
		categoryCounts[category]++
		fmt.Printf("%2d. %6d тис. осіб — %s\n", i+1, value, category)
	}

	average := float64(sum) / float64(len(values))
	fmt.Println("\nСтатистика:")
	fmt.Printf("Сума: %d тис. осіб (технічний підрахунок)\n", sum)
	fmt.Printf("Мінімум: %d тис. осіб\n", minimum)
	fmt.Printf("Максимум: %d тис. осіб\n", maximum)
	fmt.Printf("Середнє арифметичне: %.2f тис. осіб\n", average)
	firstValue := values[0]
	lastValue := values[len(values)-1]
	fmt.Printf("Перше значення: %d тис. осіб\n", firstValue)
	fmt.Printf("Останнє значення: %d тис. осіб\n", lastValue)
	difference := lastValue - firstValue
	fmt.Printf("Різниця між останнім і першим значенням: %d тис. осіб\n", difference) 
	absdifference := difference
	if absdifference < 0 {
		absdifference = -absdifference
	}
	fmt.Printf("Абсолютна різниця: %d тис. осіб\n", absdifference)
	trend := "зростання"
	if difference < 0 {
		trend = "зменшення"
	} else if difference == 0 {
		trend = "стабільність"
	}
	fmt.Printf("Тренд: %s\n", trend)

	fmt.Println("\nРозподіл за категоріями:")
	for _, category := range categoryNames {
		percent := float64(categoryCounts[category]) * 100 / float64(len(values))
		fmt.Printf("%s: %d (%.1f%%)\n", category, categoryCounts[category], percent)
	}

	nested := make(map[int]int)
	byMap := make(map[int]int)
	for i, value := range values {
		for j := 0; j < i; j++ {
			if values[j] == value {
				nested[value]++
				break
			}
		}
		byMap[value]++
	}
	for value := range nested {
		nested[value]++
	}
	fmt.Println("\nПовтори, вкладені цикли:")
	if len(nested) == 0 {
		fmt.Println("Повторів немає.")
	} else {
		valuesWithRepeats := make([]int, 0, len(nested))
		for value := range nested {
			valuesWithRepeats = append(valuesWithRepeats, value)
		}
		sort.Ints(valuesWithRepeats)
		for _, value := range valuesWithRepeats {
			fmt.Printf("%d тис. осіб — %d раз(и)\n", value, nested[value])
		}
	}
	fmt.Println("\nПовтори, map:")
	valuesWithRepeats := make([]int, 0, len(byMap))
	for value, amount := range byMap {
		if amount > 1 {
			valuesWithRepeats = append(valuesWithRepeats, value)
		}
	}
	sort.Ints(valuesWithRepeats)
	if len(valuesWithRepeats) == 0 {
		fmt.Println("Повторів немає.")
	} else {
		for _, value := range valuesWithRepeats {
			fmt.Printf("%d тис. осіб — %d раз(и)\n", value, byMap[value])
		}
	}
	same := len(nested) == len(byMap)
	for value, amount := range nested {
		if byMap[value] != amount {
			same = false
		}
	}
	fmt.Printf("Результати двох способів збігаються: %t\n", same)

	fmt.Println("\nПеревірки варіанта:")
	fmt.Printf("Усі %d значень у межах %d–%d: так\n", len(values), minValue, maxValue)
	boundaryValues := []int{500, 5000, 5001, 25000, 25001, 60000, 60001, 100000}
	boundaryCategories := []string{"мала країна", "мала країна", "середня країна", "середня країна", "велика країна", "велика країна", "дуже велика країна", "дуже велика країна"}
	boundariesOK := true
	for i, value := range boundaryValues {
		category := "дуже велика країна"
		switch {
		case value <= 5000:
			category = "мала країна"
		case value <= 25000:
			category = "середня країна"
		case value <= 60000:
			category = "велика країна"
		}
		if category != boundaryCategories[i] {
			boundariesOK = false
		}
	}
	fmt.Printf("Межі категорій 5000/5001, 25000/25001, 60000/60001: %t\n", boundariesOK)
	_, emptyCountryErr := population.Generate(5, "   ")
	fmt.Printf("Порожня назва країни повертає помилку: %t\n", emptyCountryErr != nil)

	seeded1, err1 := population.GenerateWithSeed(count, country, 42)
	seeded2, err2 := population.GenerateWithSeed(count, country, 42)
	seeded3, err3 := population.GenerateWithSeed(count, country, 43)
	if err1 != nil || err2 != nil || err3 != nil {
		fmt.Println("Не вдалося виконати перевірки GenerateWithSeed.")
		return
	}
	fmt.Printf("Однаковий seed дає однаковий зріз: %t\n", equalInts(seeded1, seeded2))
	fmt.Printf("Зміна seed змінює зріз: %t\n", !equalInts(seeded1, seeded3))

	fmt.Println("\nРучна перевірка формул для [1000, 5000, 5001, 25000, 25001]:")
	example := []int{1000, 5000, 5001, 25000, 25001}
	exampleSum := 0
	exampleMin, exampleMax := example[0], example[0]
	for _, value := range example {
		exampleSum += value
		if value < exampleMin {
			exampleMin = value
		}
		if value > exampleMax {
			exampleMax = value
		}
	}
	fmt.Printf("Сума = %d; мінімум = %d; максимум = %d; середнє = %.2f тис. осіб.\n",
		exampleSum, exampleMin, exampleMax, float64(exampleSum)/float64(len(example)))
	fmt.Println("Примітка: сума населення за різні роки наведена лише як технічна вправа, а не як окремий демографічний показник.")
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
