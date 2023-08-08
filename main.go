package main

import (
	"fmt"
	"lem-in/data"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Argument invalide")
		return
	}
	file, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println(err)
		return
	}
	defer file.Close()

	numAnts, rooms, links, err := data.ReadFile(file)
	if err != nil {
		fmt.Println(err)
		return
	}

	data.ROOM(numAnts, rooms)
	data.Links(links)
}
