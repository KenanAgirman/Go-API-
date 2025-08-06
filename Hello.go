package main

import (
	"encoding/json"
	"net/http"
)

type Person struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

var Persons = []Person{
	{Id: 1, Name: "Kenan"},
	{Id: 2, Name: "Hercule"},
	{Id: 3, Name: "Three"},
}

func main() {
	http.HandleFunc("/", Handler)
	http.HandleFunc("/person", GetPersonById)
	http.ListenAndServe("localhost:8080", nil)
}

func GetPersonById(writer http.ResponseWriter, r *http.Request) {
	writer.Header().Set("Content-Type", "application/json")

	idParam := r.URL.Query().Get("id")
	if idParam == "2" {
		json.NewEncoder(writer).Encode(Persons[1])
		return
	}

	http.Error(writer, "Person not found", http.StatusNotFound)
}

func Handler(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "application/json")
	//data := map[string]string{"message": "Kenan"}
	json.NewEncoder(writer).Encode(Persons)
}
