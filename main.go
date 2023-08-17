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
	fmt.Println(farm.NumAnts)
	// fmt.Println(farm.Rooms[12].IsEnd)
	for _, r := range farm.Rooms {
		
		fmt.Printf("%v %v %v\n", r.Name, r.X, r.Y)

	}
	for _, v := range farm.Link {
		fmt.Printf("%v\n", v)

	}
	path := []string{}
	
	paths:= farm.FindPath(0, path)
	//fmt.Println(farms)
	var optimalPaths [][]string
	optimalPaths = append(optimalPaths, paths[0])
	farm.Find(paths,optimalPaths)
	// fmt.Println(farm.Paths)
	farm.Dispatching()
	farm.ReleaseAnt()
	farm.PrintState()
	farm.MoveAnts()
	// fmt.Println( farm.Paths)
}
