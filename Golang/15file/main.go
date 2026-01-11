package main

import (
	"fmt"
	"io"
	"io/ioutil"
	"os"
)

func main() {
	// files

	content := "lets learn about file system"

	file, err := os.Create("./newfile.in")

	if err != nil{
		panic(err)
	}

	length,err := io.WriteString(file,content)

	lengthy,err := io.WriteString(file,"this is more ")

	if err != nil{
		panic(err)
	}

	fmt.Println("length is:",length)

	fmt.Println("length is:",lengthy)
	defer file.Close()
	readfile("./newfile.in")
}

func readfile(filename string){
	items , err := ioutil.ReadFile(filename)

	// if err != nil{
	// 	panic(err)
	// }
	checkNilerror(err)


	fmt.Println("file content is :",string(items))
}

func checkNilerror(err error){
	if err != nil{
		panic(err)
	}
}