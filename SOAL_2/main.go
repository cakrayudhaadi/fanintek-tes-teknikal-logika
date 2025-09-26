package main

import (
	"fmt"
	"regexp"
	"strings"
)

var wordRegex = regexp.MustCompile(`^[a-zA-Z]+(-[a-zA-Z]+)*[.,!?]?$`)

func main() {
	var soal1 = "Saat meng*ecat tembok, Agung dib_antu oleh Raihan."
	var soal2 = "Berapa u(mur minimal[ untuk !mengurus ktp?"
	var soal3 = "Masing-masing anak mendap(atkan uang jajan ya=ng be&rbeda."

	fmt.Printf("Soal a: %s\n", soal1)
	fmt.Printf("Jumlah kata: %d\n\n", countWord(soal1))

	fmt.Printf("Soal b: %s\n", soal2)
	fmt.Printf("Jumlah kata: %d\n\n", countWord(soal2))

	fmt.Printf("Soal c: %s\n", soal3)
	fmt.Printf("Jumlah kata: %d", countWord(soal3))
}

func countWord(sentence string) int {
	var wordCount = 0
	for word := range strings.SplitSeq(sentence, " ") {
		if isWord(word) {
			wordCount++
		}
	}

	return wordCount
}

func isWord(word string) bool {
	return wordRegex.MatchString(word)
}
