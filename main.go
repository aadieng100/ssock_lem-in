package main

import (
	"LemIn/models"
	"bytes"
	"fmt"
	"os"
)

func main() {
	argument := os.Args[1:]
	ant := models.Ant{}
	tunnel := models.Tunnel{}

	if len(argument) == 1 {
		file, err := os.ReadFile(argument[0])  // Récuperer le fichier
	if err != nil {
		fmt.Println(err)
	}
	var antFarm []string
	fileData := bytes.Split(file, []byte("\n"))
	 for _, v := range fileData {
		antFarm = append(antFarm, string(v))
	 }
_, Tunnel_path := AntFarm(antFarm,ant,tunnel)
	//  fmt.Println(Ant_farm.AntNbr)
	//  fmt.Println(Ant_farm.Start)
	//  fmt.Println(Ant_farm.End)
	 for _, r := range Tunnel_path.Path {
		
			fmt.Println(string(r))
		
		
	 }
	}
	
}
