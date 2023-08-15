package utils

import (
	"bufio"
	"fmt"
	"lem-in/models"
	"os"
	"strconv"
	"strings"
)

// check if the  file  argument is correct
func ReadFile(filepath string) models.Farm {
	file, err := os.Open(filepath)
	if err != nil {
		fmt.Println("could not open file")
		os.Exit(1)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var farm models.Farm
	var label string
	var start int
	var end int
	var i int
	for scanner.Scan() {
		line := scanner.Text()

		if line == "" || strings.HasPrefix(line, "#") && (strings.TrimSpace(line) != "##start" &&
			strings.TrimSpace(line) != "##end") {
			i++
			continue
		}

		if i == 0 {
			farm.NumAnts, err = strconv.Atoi(strings.TrimSpace(line))
			if err != nil || farm.NumAnts < 1 {
				fmt.Println("Invalid ants number")
				os.Exit(1)
			}
		}

		if strings.TrimSpace(line) == "##start" ||
			strings.TrimSpace(line) == "##end" {
			if strings.TrimSpace(line) == "##start" {
				start++
				label = "##start"
			} else if strings.TrimSpace(line) == "##end" {
				end++
				label = "##end"
			}

		}
		splitSpace := strings.Split(line, " ")
		splitDash := strings.Split(line, "-")
		if len(splitSpace) == 3 {
			room := farm.ValidRoom(splitSpace, label)
			farm.Rooms = append(farm.Rooms, room)
			label = ""
		}

		if len(splitDash) == 2 {
			//fmt.Println(splitDash)
			farm.ValidLink(splitDash)

		}
		i++
	}
	if start != 1 || end != 1 {
		fmt.Println("error:number of start or end room not equal to 1.")
		os.Exit(1)
	}
	return farm
}
func FindPath(ant models.Farm, currentRoom int, path []string) [][]string {
	var paths [][]string

	currentRoomObj := ant.Rooms[currentRoom]
	path = append(path, currentRoomObj.Name)

	ant.Rooms[currentRoom].Visited = true

	if ant.Rooms[currentRoom].IsEnd {
		newpath := append([]string(nil), path...)
		paths = append(paths, newpath)
		return paths
	}
	 for _,neighbor:=range currentRoomObj.Link{
		neighborRoom:= ant.Rooms[ant.GetIndexbyName(neighbor.Name)]
		if !neighborRoom.Visited{
			paths=append(paths, FindPath(ant,ant.GetIndexbyName(neighbor.Name), append([]string(nil), path...))...)
			ant.Rooms[ant.GetIndexbyName(neighbor.Name)].Visited=false
		}
	}
	currentRoomObj.Visited=false

	return paths
}


func OptimalPath(paths [][]string) [][]string {
	doubleTab := [][]string{}
	first := paths
	if len(paths) > 1 {
		for i := range first {
			for j := range paths {
				for k := range first[i] {
					for l := range paths[j] {
						if len(first[i]) > 0 && i != j && string(first[i][k]) != "start" && string(first[i][k]) != "end" && (first[i][k] == paths[j][l]) {
							if len(first[i]) < len(paths[j]) {
								continue
							}else{
								first[i] = []string{}
							}
						}
					}
				}
			}
		}
	}

	for i := range first {
		if len(first[i]) != 0 {
			doubleTab = append(doubleTab, first[i])
		}
	}
	return doubleTab
}