package main

import (
	"fmt"
	"sort"
)

// BrainrotMeme описывает структуру Brainrot-мема
type BrainrotMeme struct {
	Name       string
	TrendLevel int
	Category   string
	Views      float64
}

// FindTopTrending возвращает массив мемов с просмотрами больше minViews,
// отсортированный по убыванию TrendLevel
func FindTopTrending(memes []BrainrotMeme, minViews float64) []BrainrotMeme {
	var result []BrainrotMeme

	// Фильтруем мемы по количеству просмотров
	for _, meme := range memes {
		if meme.Views > minViews {
			result = append(result, meme)
		}
	}
	//
	// Этот код сортирует срез result по убыванию поля TrendLevel — элементы с большим TrendLevel ставятся раньше.
	sort.Slice(result, func(i, j int) bool {
		return result[i].TrendLevel > result[j].TrendLevel
	})

	return result
}

// CalculateCategoryImpact возвращает map с суммарными просмотрами по категориям
func CalculateCategoryImpact(memes []BrainrotMeme) map[string]float64 {
	impact := make(map[string]float64)

	for _, meme := range memes {
		impact[meme.Category] += meme.Views
	}

	return impact
}

// FilterByComplexCondition возвращает названия мемов, которые удовлетворяют условию:
// TrendLevel ≥ 7 ИЛИ (Views > 50 И Category == "Sigma")
func FilterByComplexCondition(memes []BrainrotMeme) []string {
	var result []string

	for _, meme := range memes {
		if meme.TrendLevel >= 7 || (meme.Views > 50 && meme.Category == "Sigma") {
			result = append(result, meme.Name)
		}
	}

	return result
}

func main() {
	// Создаём срез из 7 различных Brainrot-мемов
	memes := []BrainrotMeme{
		{Name: "Sigma Grindset", TrendLevel: 9, Category: "Sigma", Views: 120.5},
		{Name: "Skibidi Toilet", TrendLevel: 10, Category: "Skibidi", Views: 85.3},
		{Name: "Mewing Challenge", TrendLevel: 7, Category: "Mewing", Views: 45.2},
		{Name: "Subo Bratik Dance", TrendLevel: 6, Category: "Subo Bratik", Views: 30.8},
		{Name: "TUNTUNTUNSAHUR Remix", TrendLevel: 8, Category: "TUNTUNTUNSAHUR", Views: 65.7},
		{Name: "Sigma Rule #1", TrendLevel: 5, Category: "Sigma", Views: 55.1},
		{Name: "Random Meme", TrendLevel: 4, Category: "Other", Views: 15.3},
	}

	fmt.Println("=== Анализ Brainrot-контента ===")

	// 1. FindTopTrending - находим топ-трендовые мемы с просмотрами > 40
	fmt.Println("1. Топ-трендовые мемы (просмотры > 40 млн, отсортированы по TrendLevel):")
	topTrending := FindTopTrending(memes, 40.0)
	for i, meme := range topTrending {
		fmt.Printf("   %d. %s [TrendLevel: %d, Views: %.1f млн, Category: %s]\n",
			i+1, meme.Name, meme.TrendLevel, meme.Views, meme.Category)
	}
	fmt.Println()

	// 2. CalculateCategoryImpact - считаем влияние категорий
	fmt.Println("2. Влияние категорий (суммарные просмотры):")
	categoryImpact := CalculateCategoryImpact(memes)
	// Сортируем категории для красивого вывода
	var categories []string
	for cat := range categoryImpact {
		categories = append(categories, cat)
	}
	sort.Strings(categories)
	for _, cat := range categories {
		fmt.Printf("   %s: %.1f млн просмотров\n", cat, categoryImpact[cat])
	}
	fmt.Println()

	// 3. FilterByComplexCondition - фильтруем по сложному условию
	fmt.Println("3. Мемы, удовлетворяющие сложному условию (TrendLevel ≥ 7 ИЛИ Views > 50 и Category == 'Sigma'):")
	filtered := FilterByComplexCondition(memes)
	for i, name := range filtered {
		fmt.Printf("   %d. %s\n", i+1, name)
	}
	fmt.Println()
	fmt.Println("=== Анализ завершён ===")
}
