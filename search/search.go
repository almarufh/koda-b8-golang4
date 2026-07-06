package search

func SearchName(listName []string, search string) []string {
	result := []string{}
	for i := range listName {
		if listName[i] == search {
			result = append(result, listName[i])
		}
	}
	return result
}
