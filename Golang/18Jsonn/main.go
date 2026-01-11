package main

import (
	"fmt"
	"encoding/json"
)

func main(){
	fmt.Println("Json")
	Encodejson()
	Decodejson()
	

}


type cource struct{
	Name string    `json:"courcename"`
	price int
	password string  `json:"-"`
	Tags []string    `json:"tags,omitempty"`  
}


func Encodejson(){
	leocource := []cource{
		{"Reactjs",299,"abc123",[]string{"thsi is react"}},
		{"Mern ",199,"term123",[]string{"mern stacjl  iis jknjkf"}},
		{"Angular",455,"ang123",nil},
	}




// packet data as a json data


finalJson, err := json.MarshalIndent(leocource,"","\t")

if err != nil{
	panic(err)
}

fmt.Printf("%s\n",finalJson)

}



func Decodejson() {
	jsonDataFromWeb := []byte(`
	{
		"courcename": "Reactjs",
		"tags": ["this is react"]
	}
	`)

	var leocource cource

	// Check if JSON is valid
	if json.Valid(jsonDataFromWeb) {
		fmt.Println("JSON was valid")

		err := json.Unmarshal(jsonDataFromWeb, &leocource)
		if err != nil {
			panic(err)
		}

		fmt.Printf("%+v\n", leocource)
	} else {
		fmt.Println("JSON was NOT valid")
	}



	var onlineData map[string]interface{}
	json.Unmarshal(jsonDataFromWeb,&onlineData)
	fmt.Printf("%#v",onlineData)

	for k,v := range onlineData{
		fmt.Printf("key %v and value %v ans type is :%T\n",k,v,v)
	}
}
