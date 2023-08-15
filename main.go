package main

import (
	"fmt"
	"lem-in/utils"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Argument invalide")
		return
	}
	farm := utils.ReadFile(os.Args[1])
	// fmt.Println(farm.Rooms[12].IsEnd)
	for _, r := range farm.Rooms {
		fmt.Printf("%v %v %v\n", r.Name, r.X, r.Y)

	}
	path := []string{}
	
	farms:= utils.FindPath( farm ,0, path)
	//fmt.Println(farms)
	paths := utils.Find(farms,farm)
	fmt.Println( paths)


}
