package	main

import (
	"fmt")	

func main() {	

	//making maps 
	languages := make(map[string]string)
	languages["JS"] = "JavaScript"
	languages["PY"] = "Python"
	languages["RB"] = "Ruby"
	languages["GO"] = "GoLang"
	languages["TS"] = "TypeScript"

	fmt.Println("Languages:", languages)
	fmt.Println("Length of languages:", len(languages))

	delete(languages, "RB")
	fmt.Println("Languages after deletion:", languages)
// loop 
	for key,value := range languages {
		fmt.Printf("Key: %v, Value: %v\n", key, value)
	}
//same loop but with ,_ rule 
		for _,value := range languages {
		fmt.Printf("Key: v, Value: %v\n", value)
		}
}