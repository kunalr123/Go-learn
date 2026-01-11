package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

// model for course

type Cource struct {
	CourceId   string  `json:"courceid"`
	CourceName string  `json:"coursename"`
	Author     *Author `json:"author"`
}

type Author struct {
	Fullname string `json:"fullname"`
	Website  string `json:"website"`
}

// fake db
var Cources []Cource

// helpers
func (c *Cource) IsEmpty() bool {
	return c.CourceName == ""
}

// serve home route
func serveHome(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("<h1>welcome to api</h1>"))
}

func getALLCpurces(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Get all courses")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Cources)
}

func getOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Get one course")

	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)

	for _, course := range Cources {
		if course.CourceId == params["id"] {
			json.NewEncoder(w).Encode(course)
			return
		}
	}

	json.NewEncoder(w).Encode("No course found")
}

func createOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Create one course")

	w.Header().Set("Content-Type", "application/json")

	if r.Body == nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode("Please send some data")
		return
	}

	var course Cource

	err := json.NewDecoder(r.Body).Decode(&course)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode("Invalid JSON")
		return
	}

	if course.IsEmpty() {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode("Please send valid course data")
		return
	}

	rand.Seed(time.Now().UnixNano())
	course.CourceId = strconv.Itoa(rand.Intn(100000))

	Cources = append(Cources, course)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(course)
}

func updateoencource(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Update one course")

	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)

	for index, cource := range Cources {
		if cource.CourceId == params["id"] {
			Cources = append(Cources[:index], Cources[index+1:]...)

			var cource Cource
			_ = json.NewDecoder(r.Body).Decode(&cource)
			cource.CourceId = params["id"]

			Cources = append(Cources, cource)
			json.NewEncoder(w).Encode(cource)
			return
		}
	}
}

func deleteonecource(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Delete one course")

	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)

	for index, cource := range Cources {
		if cource.CourceId == params["id"] {
			Cources = append(Cources[:index], Cources[index+1:]...)
			break
		}
	}
}

func main() {
	fmt.Println("API")

	r := mux.NewRouter()

	// seeding
	Cources = append(Cources, Cource{
		CourceId:   "2",
		CourceName: "Reactjs",
		Author:     &Author{Fullname: "Kunal", Website: "kunal.dev"},
	})
	Cources = append(Cources, Cource{
		CourceId:   "4",
		CourceName: "Nodejs",
		Author:     &Author{Fullname: "Me", Website: "kunal.dev"},
	})

	// routing
	r.HandleFunc("/", serveHome).Methods("GET")
	r.HandleFunc("/cources", getALLCpurces).Methods("GET")
	r.HandleFunc("/cource/{id}", getOneCourse).Methods("GET")
	r.HandleFunc("/cource", createOneCourse).Methods("POST")
	r.HandleFunc("/cource/{id}", updateoencource).Methods("PUT")
	r.HandleFunc("/cource/{id}", deleteonecource).Methods("DELETE")

	log.Fatal(http.ListenAndServe(":4000", r))
}
