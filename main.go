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
		if r.Name == farm.Start {
			fmt.Println("##start")
			fmt.Printf("%v %v %v\n", r.Name, r.X, r.Y)
		}else if r.Name == farm.End{
			fmt.Println("##end")
			fmt.Printf("%v %v %v\n", r.Name, r.X, r.Y)
		}else{
			fmt.Printf("%v %v %v\n", r.Name, r.X, r.Y)
		}
		

	}
	for _, v := range farm.Link {
		fmt.Printf("%v\n", v)

	}
	fmt.Println()
	path := []string{}
	
	paths:= farm.FindPath(farm.GetIndexbyName(farm.Start), path)
	//fmt.Println(farms)
	var optimalPaths [][]string
	optimalPaths = append(optimalPaths, paths[0])
	farm.FindDisjointPath(paths,optimalPaths)
	// fmt.Println(farm.Paths)
	farm.Dispatching()
	farm.ReleaseAnt()
	farm.PrintState()
	farm.MoveAnts()
	// fmt.Println( farm.Paths)
}
