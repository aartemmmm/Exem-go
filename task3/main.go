package main

import (
	"fmt"
	"strings"
)

func encryptWord(word string) string {
	if len(word) <= 1 {
		return word
	}

	firstChar := string(word[0])
	rest := word[1:]
	reversed := ""
	for i := len(rest) - 1; i >= 0; i-- {
		reversed += string(rest[i])
	}

	return firstChar + reversed
}

func encryptPhrase(phrase string) string {
	words := strings.Fields(phrase)

	var result []string
	for _, word := range words {
		result = append(result, encryptWord(word))
	}

	return strings.Join(result, " ")
}

func main() {
	fmt.Println("=== Шифратор фраз ===")
	fmt.Println()

	testPhrases := []string{
		"Pepe Schnele is a legend",
		"Hello World",
		"Go programming language",
		"a b c",
		"Single",
	}

	for _, phrase := range testPhrases {
		encrypted := encryptPhrase(phrase)
		fmt.Printf("Исходная фраза: \"%s\"\n", phrase)
		fmt.Printf("Зашифрованная:  \"%s\"\n", encrypted)
		fmt.Println()
	}

	fmt.Println("=== Тестирование завершено ===")
}
