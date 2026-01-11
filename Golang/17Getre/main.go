package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
	// "strings"
)

func main(){
	fmt.Println("welcome to this")
	PerformGetRequest()
	PerformPostrequest()
	PerformGetRequest()
}


func PerformGetRequest(){
	const myurl = "http://localhost:3000/get"

	response, err := http.Get(myurl)

	if err != nil{
		panic(err)
	}

	defer response.Body.Close()

	fmt.Println("response status",response.StatusCode)
	fmt.Println("content length",response.ContentLength)
   
	var responseString strings.Builder

    content, _ := ioutil.ReadAll(response.Body)

	bytecount,_ := responseString.Write(content)
	fmt.Println("Bytecount is:",bytecount)
	fmt.Println(responseString.String())
   
	fmt.Println(string(content))




}

func PerformPostrequest(){

	const myurl = "http://localhost:3000/post"

	requestBody := strings.NewReader(`
	{
	    "courcename":"golang",
		"price":"0",
		"platform":"yt"
      } 
	`)

	response,err := http.Post(myurl,"application/json",requestBody)

    if err != nil{{
		panic(err)
	}}
	defer response.Body.Close()

	content,_ := ioutil.ReadAll(response.Body)

	fmt.Println(string(content))
	

	
}

func perforPostForm(){
	const myurl = "http://localhost:3000/postform"

	data := url.Values{}
	data.Add{"firstname","kunal"}
	data.Add{"lastname","Rathod"}

	response,err := http.PostForm(myurl,data)

	if err != nil{
		panic(err)
	}

	defer response.Body.Close()

	content,_ := ioutil.ReadAll(response.Body)

	fmt.Println(string(content))




}

