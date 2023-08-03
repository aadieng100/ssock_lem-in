package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Room struct {
	Name    string
	IsStart bool
	IsEnd   bool
}

type Tunnel struct {
	Rooms []string
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Utilisation: go run main.go <fichier_d'entrée>")
		return
	}

	filename := os.Args[1]
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Erreur lors de l'ouverture du fichier:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var antsCount int
	var rooms []Room
	var tunnels []Tunnel

	var Start bool
	var End bool

	for scanner.Scan() {
		line := scanner.Text()

		if line == "##start" {
			Start = true
			continue
		}

		if line == "##end" {
			End = true
			continue
		}

		// Vérifier le nombre de fourmis
		if strings.HasPrefix(line, "#") {
			continue // Ignorer les commentaires
		}

		if antsCount == 0 {
			antsCount, err = strconv.Atoi(line)
			if err != nil {
				fmt.Println("Nombre de fourmis invalide:", line)
				return
			}
		} else {
			parts := strings.Split(line, " ")
			if len(parts) == 1 {
				// Cette ligne contient le nom d'une pièce
				roomName := parts[0]
				rooms = append(rooms, Room{
					Name:    roomName,
					IsStart: Start,
					IsEnd:   End,
				})
				
				Start = false
				End = false
			} else if len(parts) > 1 {
				// Cette ligne contient un tunnel
				tunnelRooms := parts
				tunnels = append(tunnels, Tunnel{
					Rooms: tunnelRooms,
				})
			}
		}
	}

	// Vérifier s'il y a des erreurs lors de la lecture du fichier
	if err := scanner.Err(); err != nil {
		fmt.Println("Erreur lors de la lecture du fichier:", err)
		return
	}

	// Afficher les informations extraites pour validation
	fmt.Println("Nombre de fourmis:", antsCount)
	
	for _, room := range rooms {
		fmt.Printf("%s (Départ: %v, Arrivée: %v)\n", room.Name, room.IsStart, room.IsEnd)
	}
	
	for _, tunnel := range tunnels {
		fmt.Printf("Pièces du tunnel: %v\n", tunnel.Rooms)
	}
}
