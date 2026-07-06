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
	result := search.SearcName(listName, "Dimas")
	fmt.Println(result)
}
