package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type person struct {
	First string `json:"first"`
}

type personList []person

func main() {
	p1 := person{
		First: "Martin",
	}

	p2 := person{
		First: "Mark",
	}

	xp := personList{p1, p2}

	marshalledData, err := json.Marshal(xp)

	if err != nil {
		log.Panic(err)
	}

	fmt.Println("Print json: ", string(marshalledData))

	xp2 := personList{}

	err = json.Unmarshal(marshalledData, &xp2)
	if err != nil {
		log.Panic(err)
	}
	fmt.Println("back into Go data structure: ", xp2)
}
