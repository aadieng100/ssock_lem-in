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

	if err := farm.Validate(); err != nil {
		fmt.Println(err)
		return
	}

	path := []string{}

	paths := farm.FindPath(farm.GetIndexbyName(farm.Start), path)
	//fmt.Println(farms)
	if len(paths) == 0 {
		fmt.Println("no path found")
		os.Exit(1)

	}

	utils.PrintFarmInfo(farm)

	farm.FindDisjointPath(paths)
	// fmt.Println(farm.Paths)
	farm.Dispatching()
	farm.ReleaseAnt()
	farm.PrintState()
	farm.MoveAnts()

}
