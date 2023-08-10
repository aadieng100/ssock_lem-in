package data

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Room struct {
	Name string
	X, Y int
}

type Link struct {
	Room1, Room2 string
}

func ReadFile(file *os.File) (int, []Room, []Link, error) {
	var numAnts int
	var rooms []Room
	var links []Link

	scanner := bufio.NewScanner(file)
	startRoomFound := false
	endRoomFound := false
	var start int
	var end int
	for scanner.Scan() {
		line := scanner.Text()
		if line == "##start" {
			start++
		}
		if line == "##end" {
			end++
		}

		if strings.HasPrefix(line, "#") && (line != "##start" && line != "##end") || line == "" {
			continue
		}

		if numAnts == 0 {
			var err error
			numAnts, err = strconv.Atoi(line)
			if err != nil {
				return 0, nil, nil, fmt.Errorf("erreur : nombre de fourmis invalide : %s", line)
			}

			continue
		}


		if strings.HasPrefix(line, "##") {
			if line == "##start" || line == "##end" {
				if scanner.Scan() {
					roomLine := scanner.Text()
					roomData := strings.Fields(roomLine)
					if len(roomData) != 3 {
						return 0, nil, nil, fmt.Errorf("erreur : format de données invalide pour la salle de départ ou d'arrivée : %s", roomLine)
					}
					x, errX := strconv.Atoi(roomData[1])
					y, errY := strconv.Atoi(roomData[2])
					if errX != nil || errY != nil {
						return 0, nil, nil, fmt.Errorf("erreur : coordonnées invalides pour la salle de départ ou d'arrivée : %s", roomLine)
					}

					if roomData[0] == "##start" {
						if startRoomFound {
							return 0, nil, nil, fmt.Errorf("erreur : plusieurs salles de départ définies")
						}
						startRoomFound = true
						rooms = append(rooms, Room{Name: roomData[1], X: x, Y: y}) // Utiliser roomData[1] comme nom de salle
						fmt.Println("Salle de départ :", roomData[1], x, ",", y)
					} else if roomData[0] == "##end" {
						if endRoomFound {
							return 0, nil, nil, fmt.Errorf("erreur : plusieurs salles de fin définies")
						}
						endRoomFound = true
						rooms = append(rooms, Room{Name: roomData[1], X: x, Y: y}) // Utiliser roomData[1] comme nom de salle
						fmt.Println("Salle d'arrivée :", roomData[1], x, ",", y)
					}
						// } else {
					// 	return 0, nil, nil, fmt.Errorf("erreur : commande invalide : %s", roomData[0])
					// }
				} else {
					return 0, nil, nil, fmt.Errorf("erreur : format de données invalide pour la salle de départ ou d'arrivée")
				}
			} else {
				// Ignore other commands
				continue
			}
		} else {
			if strings.Contains(line, "-") {
				// Process links
				linkPart := strings.Split(line, "-")
				if len(linkPart) != 2 || linkPart[0] == linkPart[1] || linkPart[1] == "" || linkPart[0] == "" {
					return 0, nil, nil, fmt.Errorf("erreur : format invalid for the link : %s", line)
				}

				link := Link{Room1: linkPart[0], Room2: linkPart[1]}
				links = append(links, link)
			} else {
				// Process room data
				roomData := strings.Fields(line)
				if len(roomData) != 3 {
					return 0, nil, nil, fmt.Errorf("erreur : format invalid : %s", line)
				}
				x, errX := strconv.Atoi(roomData[1])
				y, errY := strconv.Atoi(roomData[2])
				if errX != nil || errY != nil {
					return 0, nil, nil, fmt.Errorf("erreur : coordonates invalid: %s", line)
				}
				if roomData[0] != "##start" && roomData[0] != "##end" {
					rooms = append(rooms, Room{Name: roomData[0], X: x, Y: y})
				}
				if strings.HasPrefix(roomData[0], "l") {
					return 0, nil, nil, fmt.Errorf("erreur : le nom de salle ne peut pas commencer par 'l' : %s", line)
				}
			}
		}
		//startRoomFound = false
	}
	if start != 1 || end != 1 {

		return 0, nil, nil, fmt.Errorf("erreur: le nombre de départ ou fin est different de 1")

	}
	return numAnts, rooms, links, nil
}

func ROOM(numAnts int, rooms []Room) {
	fmt.Println("Nombre de fourmis :", numAnts)
	fmt.Println("Rooms:")
	for _, room := range rooms {
		fmt.Println(room.Name, room.X, room.Y)
	}
}

func Links(links []Link) {
	fmt.Println("Links :")
	for _, link := range links {
		fmt.Println(link.Room1, "-", link.Room2)
	}
}
