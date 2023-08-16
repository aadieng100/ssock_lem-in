package models

import (
	"fmt"
	"os"
	"strconv"
)

type Farm struct {
	NumAnts int
	Rooms   []Room
	Paths   []Path
	Start   string
	End     string
}

// check  if the room is exit
func (f *Farm) ValidRoom(tabLine []string, label string) Room {
	var room Room
	var err error
	room.Name = tabLine[0]
	room.X, err = strconv.Atoi(tabLine[1])
	if err != nil {

		fmt.Printf("invalid coordinate  %v\n", room.Name)
		os.Exit(1)
	}
	room.Y, err = strconv.Atoi(tabLine[2])
	if err != nil {
		fmt.Printf("invalid coordinate %v\n", room.Name)
		os.Exit(1)
	}

	if f.roomExist(room) {
		fmt.Printf("error: duplicated room %v\n", room.Name)
		os.Exit(1)
	}
	if room.Name[0] == 'L' {
		fmt.Printf("error: room cannot be start with \"L\" %v\n", room.Name)
		os.Exit(1)
	}
	if label == "##start" {
		room.IsStart = true
		f.Start = room.Name
	} else if label == "##end" {
		room.IsEnd = true
		f.End = room.Name
	}

	return room
}

func (f *Farm) roomExist(room Room) bool {
	for _, r := range f.Rooms {
		if r.Name == room.Name {
			return true
		}
	}
	return false
}

// check if the link  is correct
func (f *Farm) ValidLink(tabline []string) {
	for i, room1 := range f.Rooms {
		if room1.Name == tabline[0] {
			for j, room2 := range f.Rooms {
				if room2.Name == tabline[1] {
					if room1.Name == room2.Name {
						fmt.Printf(" error: room cannot be linked to itself %v\n", room2.Name)
						os.Exit(1)
					}
					//fmt.Println("try")
					f.Rooms[i].Link = append(f.Rooms[i].Link, room2)
					f.Rooms[j].Link = append(f.Rooms[j].Link, room1)
				}

			}
		}
	}

}

func (f *Farm) GetIndexbyName(name string) int {
	for index, room := range f.Rooms {
		if room.Name == name {
			return index
		}
	}
	return -1
}

func (farm *Farm) FindPath(currentRoom int, path []string) [][]string {
	var paths [][]string

	currentRoomObj := farm.Rooms[currentRoom]
	path = append(path, currentRoomObj.Name)

	farm.Rooms[currentRoom].Visited = true
	if farm.Rooms[currentRoom].IsEnd {

		newpath := append([]string(nil), path...)
		paths = append(paths, newpath)
		return paths
	}

	for _, neighbor := range currentRoomObj.Link {
		neighborRoom := farm.Rooms[farm.GetIndexbyName(neighbor.Name)]
		if !neighborRoom.Visited {
			paths = append(paths, farm.FindPath(farm.GetIndexbyName(neighbor.Name), append([]string(nil), path...))...)
			farm.Rooms[farm.GetIndexbyName(neighbor.Name)].Visited = false
		}
	}
	//currentRoomObj.Visited = false
	// farm.Rooms[farm.GetIndexbyName(farm.Start)].Visited = false
	// farm.Rooms[farm.GetIndexbyName(farm.End)].Visited = false

	return paths
}

func (farm *Farm) Find(paths [][]string, optimalPaths [][]string) [][]string {
	for _, v := range optimalPaths {
		for _, r := range paths {

			if farm.IsOptimal(v, r, optimalPaths) {
				optimalPaths = append(optimalPaths, r)
			}
		}
	}
	return optimalPaths
}

func (farm *Farm) IsOptimal(path1 []string, path2 []string, optimalPaths [][]string) bool {
	for _, v := range path1 {
		if v == farm.Start || v == farm.End {
			continue
		}
		for _, r := range path2 {
			if r == v || farm.IsInPath(optimalPaths,r){
				return false
			}
		}
	}
	return true
}

func (farm *Farm) IsInPath(paths [][]string, room string) bool {
	for _, path := range paths {
		for _, r := range path {
			if r == farm.Start || r == farm.End {
				continue
			}
			if r == room {
				return true
			}
		}
	}
	return false
}
