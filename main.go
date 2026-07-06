package main

import (
	"fmt"
)

func searcName(listName []string, search string) []string {
	result := []string{}
	for i := range listName {
		if listName[i] == search {
			result = append(result, listName[i])
		}
	}
	return result
}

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
	search := searcName(listName, "anto")
	fmt.Println(search)
}
