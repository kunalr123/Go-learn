package main

import (
	"fmt"
	"sort"
)

func main() {
	// slices

	var fruitlist = []string{"mango", "banana", "papaya"}

	fmt.Println(fruitlist)
	fmt.Printf("type is %T\n", fruitlist)

	fruitlist = append(fruitlist, "peach", "apple")
	fmt.Println(fruitlist)

	fruitlist = append(fruitlist[:3])
	fruitlist = append(fruitlist[1:3])

	fmt.Println(fruitlist)

   highscore := make([]int,4)

   highscore[0] = 11
   highscore[1] = 22
   highscore[2] = 33
   highscore[3] = 23

    fmt.Println(highscore)

    fmt.Println("size is :" ,len(highscore))

   highscore = append(highscore, 44,55,66)
   fmt.Println(highscore)
   fmt.Println("size is :" ,len(highscore))

// remove particular index

var index int = 2

highscore = append(highscore[:index],highscore[index+1:]...)
   fmt.Println(highscore)

   fmt.Println(sort.IntsAreSorted(highscore))
   sort.Ints(highscore)
   fmt.Println(highscore)


}