package main

import (
	"fmt"
	"hello_world/fetch"
	"log"
)

type ToDo struct {
	UserId    int    `json:"userId"`
	Id        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

type Response = []ToDo

func main() {

	res, err := fetch.Get[Response]("https://jsonplaceholder.typicode.com/todos")

	if err != nil {
		log.Fatal(err)
	}

	fmt.Print(len(*res))

}
