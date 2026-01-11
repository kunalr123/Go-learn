package main

import (
	"fmt"
	"io/ioutil"
	// "io"
	"net/http"
)

const url = "https://en.wikipedia.org/wiki/Go"

func main() {

	response, err := http.Get(url)

	if err != nil {
		panic(err)
	}

	fmt.Printf("type is response is : %T\n",response)

	content,err := ioutil.ReadAll(response.Body)

	if err != nil {
		panic(err)
	}

	fmt.Println(string(content))

	defer response.Body.Close()





}