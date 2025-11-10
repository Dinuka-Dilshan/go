package main

import (
	"encoding/json"
	"fmt"
)

type Person struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type Request struct {
	People []Person `json:"people"`
}

func main() {
	res, err := json.Marshal(Request{People: []Person{{Name: "dinuka", Age: 27}}})
	if err != nil {
		fmt.Print(err)
	}
	fmt.Print(string(res))

}
