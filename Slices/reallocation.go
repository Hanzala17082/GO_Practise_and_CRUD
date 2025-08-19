package reallocation

import (
	"fmt"
	"sort"
)

func reallocation() {
	highscores := make([]int, 2)
	highscores[0] = 100
	highscores[1] = 200

	fmt.Println("Highscores:", highscores)
	fmt.Println("Length of highscores:", len(highscores))

	// Reallocation of slice
	highscores = append(highscores, 100, 450, 230)
	fmt.Println("Highscores after reallocation:", highscores)
	fmt.Println("Length of highscores after reallocation:", len(highscores))

	// checking if the slice is sorted
	fmt.Println(sort.IntsAreSorted(highscores))
	// sorted slices
	sort.Ints(highscores)
	fmt.Println("Sorted Highscores:", highscores)

	// checking if the slice is sorted
	fmt.Println(sort.IntsAreSorted(highscores))

	// removing in slices by appending
	var index int = 2
	highscores = append(highscores[:index], highscores[index+1:]...)
	fmt.Println("Highscores after removing index 2:", highscores)

}
