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
lco:
	if scanner.Scan() {
		if scanner.Text() == "" || strings.HasPrefix(scanner.Text(), "#") {
			goto lco
		}
		farm.NumAnts, err = strconv.Atoi(scanner.Text())
		if err != nil || farm.NumAnts < 1 {
			fmt.Println("Invalid ants number")
			os.Exit(1)
		}
	}
	for scanner.Scan() {
		line := scanner.Text()

		if line == "" || strings.HasPrefix(line, "#") && (line != "##start" &&
			line != "##end") {
			i++
			continue
		}

		// if i == 0 {
		// 	farm.NumAnts, err = strconv.Atoi(line)
		// 	if err != nil || farm.NumAnts < 1 {
		// 		fmt.Println("Invalid ants number")
		// 		os.Exit(1)
		// 	}
		// }

		if line == "##start" ||
			line == "##end" {
			if line == "##start" {
				start++
				label = "##start"
			} else if line == "##end" {
				end++
				label = "##end"
			}
			continue

		}
		splitSpace := strings.Fields(line)
		splitDash := []string{}
		for z := 0; z < len(line); z++ {
			if z+1 < len(line) && z-1 >= 0 && string(line[z]) == "-" && (string(line[z-1]) != " " && string(line[z+1]) != " ") {
				splitDash = strings.Split(line, "-")
		 	}
		}

		if len(splitSpace) == 3 {
			room := farm.ValidRoom(splitSpace, label)
			farm.Rooms = append(farm.Rooms, room)
			label = ""
		}

		if len(splitDash) == 2 {
			//fmt.Println(splitDash)
			if !farm.ValidLink(splitDash) {
				fmt.Println("error: link on an unexisting room")
				os.Exit(1)
			}

			x := splitDash[0] + "-" + splitDash[1]
			farm.Link = append(farm.Link, x)

		} else if len(splitDash) > 2 {
			fmt.Println("error: bad link")
			os.Exit(0)
		}

		i++
	}
	if start != 1 || end != 1 {
		fmt.Println("error:number of start or end room not equal to 1.")
		os.Exit(1)
	}
	return farm
}

func PrintFarmInfo(farm models.Farm) {
	fmt.Println(farm.NumAnts)
	for _, r := range farm.Rooms {
		if r.Name == farm.Start {
			fmt.Println("##start")
			fmt.Printf("%v %v %v\n", r.Name, r.X, r.Y)
		} else if r.Name == farm.End {
			fmt.Println("##end")
			fmt.Printf("%v %v %v\n", r.Name, r.X, r.Y)
		} else {
			fmt.Printf("%v %v %v\n", r.Name, r.X, r.Y)
		}
	}
	for _, v := range farm.Link {
		fmt.Printf("%v\n", v)

	}
	fmt.Println()
}
