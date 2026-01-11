package main

import "fmt"

func main() {
	print()
	fmt.Println("main pinted")
	fmt.Println(adder(2,3))

	total := proadder(2,3,5,56,)
	fmt.Println(total)


}

func print() {
	fmt.Println("print printed ")
}

func adder(n int ,m int)int{
   return n +m
}

func proadder(values ...int)int{
	total := 0
	for _,val := range values{
		total += val
	}

	return total
}