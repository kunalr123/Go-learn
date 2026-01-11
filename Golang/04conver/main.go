package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("wlcome to app")

	fmt.Println("please rate us :")

    reader := bufio.NewReader(os.Stdin)

	input,_ := reader.ReadString('\n')
	fmt.Println("yiour rate is :",input)
	fmt.Printf("yiour rate type is %T",input)

	Newrating, err := strconv.ParseFloat(strings.TrimSpace(input),64)

	if err != nil{
		fmt.Println("error")
	}else{
 
		fmt.Println("added one:", Newrating +1)
	}






}