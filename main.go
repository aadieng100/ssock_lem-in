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

	if err:= farm.Validate(); err != nil {
		fmt.Println(err)
		return
	}


	utils.PrintFarmInfo(farm)
	path := []string{}
	
	paths:= farm.FindPath(farm.GetIndexbyName(farm.Start), path)
	//fmt.Println(farms)
	var optimalPaths [][]string
	if len(paths) == 0{
		os.Exit(0)
	}
	optimalPaths = append(optimalPaths, paths[0])
	farm.FindDisjointPath(paths,optimalPaths)
	// fmt.Println(farm.Paths)
	farm.Dispatching()
	farm.ReleaseAnt()
	farm.PrintState()
	farm.MoveAnts()
	
}
