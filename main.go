package main

import (
	"fmt"
	"search/search"
)

func main() {
	listName := []string{
		"Rafli",
		"Bildan",
		"Zaky",
		"Fajar",
		"Wahyu",
		"Dimas",
		"Ryan",
		"Muftin",
	}
	var inputSearch string
	fmt.Print("---------------------\n\nSearch Name : ")
	fmt.Scanf("%s", &inputSearch)
	found := search.SearchName(listName, inputSearch)
	if len(found) > 0 {
		fmt.Println("\nBerhasil menemukan : ", found)
	} else {
		fmt.Println("\nTidak ditemukan : ", found)
	}
	fmt.Printf("\n\n----------------------\n\n")
}
