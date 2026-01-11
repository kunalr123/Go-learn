package main

import (
	"fmt"
	"net/http"
	"sync"
	// "time"
)




// goroutiuiners


// func task(name string) {
// 	for i := 1; i <= 3; i++ {
// 		fmt.Println(name, i)
// 		time.Sleep(3 * time.Millisecond)
// 	}
// }

// func main() {
// 	go task("Task A")
// 	go task("Task B")

// 	time.Sleep(3 * time.Second)
// }


// Concurrency means handling multiple tasks at the same time, but not necessarily executing them at the exact same moment.'
// Parallelism means executing multiple tasks at the exact same time.

// Think of it as:

// “Multiple tasks are running simultaneously.”


// waitgoips 


var signals =[]string{"test"}

var wg sync.WaitGroup


// mutex for lockk on memory space 
var mut sync.Mutex 

func main(){

	 websites := []string{
	"https://go.dev",
	"https://google.com",
	"https://fb.com",
	"https://github.com",
}

for _,web := range websites{
	go getStatuscode(web)
	wg.Add(1)

}
wg.Wait()

}


func getStatuscode(endpoint string){

	defer wg.Done()
	res, err := http.Get(endpoint)

	if err != nil{
		fmt.Println("No endpoint")
	}else{
    mut.Lock()
		signals = append(signals,endpoint)
    mut.Unlock()
		fmt.Printf("%d status code for %s\n",res.StatusCode,endpoint)
	}


}