package main

import (
	"fmt"
	"log"
	"net/http"
	 "netflix/routes"
)

func main() {
	fmt.Println("MOngo km")

	r := router.Router()

	fmt.Println("server is listening...")
	log.Fatal(http.ListenAndServe(":3000", r))
	fmt.Println("listenig at 3000 .....")

}
