package main

import (
	"fmt"
)

func main() {
	var soal1 = [...]int{10, 20, 20, 10, 10, 30, 50, 10, 20}
	var soal2 = [...]int{6, 5, 2, 3, 5, 2, 2, 1, 1, 5, 1, 3, 3, 3, 5}
	var soal3 = [...]int{1, 1, 3, 1, 2, 1, 3, 3, 3, 3}

	fmt.Printf("Soal a: %v\n", soal1)
	fmt.Printf("Jumlah pasang kaos kaki: %d\n\n", hitungPasangKaosKaki(soal1[:]))

	fmt.Printf("Soal b: %v\n", soal2)
	fmt.Printf("Jumlah pasang kaos kaki: %d\n\n", hitungPasangKaosKaki(soal2[:]))

	fmt.Printf("Soal c: %v\n", soal3)
	fmt.Printf("Jumlah pasang kaos kaki: %d", hitungPasangKaosKaki(soal3[:]))
}

func hitungPasangKaosKaki(input []int) int {
	var collectionSocks = make(map[int]int)

	for _, sock := range input {
		collectionSocks[sock]++
	}

	var totalPair = 0
	for _, value := range collectionSocks {
		totalPair += value / 2
	}

	return totalPair
}
