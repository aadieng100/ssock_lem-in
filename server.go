package main

import (
	"LemIn/models"
	"strconv"
	"strings"
)

func ValidFomat(str []string) {

}

func AntFarm(str []string, ant models.Ant, tunnel models.Tunnel) (models.Ant, models.Tunnel) {
	if len(str) > 5 {
		ant.AntNbr, _ = strconv.Atoi(str[0]) // nombre de fourmis

		indexStart := 0
		indexEnd := 0
		for i, v := range str { // Recuperer les noms des rooms Start et End

			if strings.HasPrefix(v, "##start") {
				indexStart = i
				tmp := strings.Split(str[i+1], " ")
				ant.Start = tmp[0]
			}
			if strings.HasPrefix(v, "##end") {
				indexEnd = i
				tmp := strings.Split(str[i+1], " ")
				ant.End = tmp[0]
			}
		}

		for j := range str { // Recuperer les noms des autres Rooms
			if j > (indexStart+1) && j < indexEnd {
				tmp := strings.Split(str[j], " ")
				ant.Room.Name += tmp[0]
			}
			if j > (indexEnd+1) && j < (len(str)-1) {
				tunnel.Path = append(tunnel.Path, str[j])

			}

		}
	}
	//fmt.Printf("%v %v", indexEnd,indexStart)
	return ant, tunnel
}
func ValidPath(path []string, tunnel models.Tunnel)  {
	
}
