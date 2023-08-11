package utils

import (
	"bufio"
	"fmt"
	"lem-in/models"
	"os"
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
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || strings.HasPrefix(line, "#") && (strings.TrimSpace(line) != "##start" &&
			strings.TrimSpace(line) != "##end") {
			continue
		}
		if strings.TrimSpace(line) == "##start" ||
			strings.TrimSpace(line) == "##end" {
			label = strings.TrimSpace(line)
			continue
		}

		splitSpace := strings.Split(line, " ")
		 splitDash:= strings.Split(line, "-")
		if len(splitSpace) == 3 {
			room := farm.ValidRoom(splitSpace, label)
			farm.Rooms = append(farm.Rooms, room)
			label = ""
		}
		if len(splitDash) == 2 {
			farm.ValidLink(splitDash)
		}
	}
	return farm
}
