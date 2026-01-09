package main

import (
	"fmt"
	"strings"
)

func encryptWord(word string) string {
	runes := []rune(word)

	if len(runes) <= 1 {
		return word
	}

	firstChar := string(runes[0])
	reversed := ""
	for i := len(runes) - 1; i >= 1; i-- {
		reversed += string(runes[i])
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
		"Привет",
		"Русский язык",
		"Программирование на Go",
	}

	for _, phrase := range testPhrases {
		encrypted := encryptPhrase(phrase)
		fmt.Printf("Исходная фраза: \"%s\"\n", phrase)
		fmt.Printf("Зашифрованная:  \"%s\"\n", encrypted)
		fmt.Println()
	}

}
