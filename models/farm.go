package models

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
)

type Farm struct {
	NumAnts int
	Rooms   []Room
	Paths   []Path
	Start   string
	End     string
	Link    []string
}
func IsFloat(s string)(float64 ,error){
	x , err:= strconv.ParseFloat(s,64)
	return x , err
}

// check  if the room is exit
func (f *Farm) ValidRoom(tabLine []string, label string) Room {
    var room Room
    var err error
    room.Name = tabLine[0]
    room.X, err = IsFloat(tabLine[1])
    if err != nil {
        fmt.Printf("invalid coordinate %v\n", room.Name)
        os.Exit(1)
    }
    room.Y, err = IsFloat(tabLine[2])
    if err != nil {
        fmt.Printf("invalid coordinate %v\n", room.Name)
        os.Exit(1)
    }

    if f.roomExist(room) {
        fmt.Printf("error: duplicated room %v\n", room.Name)
        os.Exit(1)
    }

    // Vérification des coordonnées en doublon
    if f.DuplicateCoordinates(room) {
        fmt.Printf("error: duplicate coordinates for room %v\n", room.Name)
        os.Exit(1)
    }

    if room.Name[0] == 'L' || strings.Contains(room.Name, "-") {
        fmt.Printf("error: room cannot start with \"L\" %v\n", room.Name)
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

func (f *Farm) DuplicateCoordinates(newRoom Room) bool {
    for _, room := range f.Rooms {
        if room.X == newRoom.X && room.Y == newRoom.Y {
            return true
        }
    }
    return false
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
func (f *Farm) ValidLink(tabline []string) bool {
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
					return true
				}

			}
		}
	}
	return false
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

	return paths
}

func (farm *Farm) FindDisjointPath(paths [][]string) {
	var filteredPaths = make(chan [][]string)
	var optimalPaths [][]string

	for _, v := range paths {
		go farm.FilterPAths(filteredPaths, paths, v)
	}
	var minPathLen = paths[0]
	var maxPaths [][]string

	for i := 0; i < len(paths); i++ {
		p := <-filteredPaths
		for _, v := range p {
			if len(v) < len(minPathLen) {
				minPathLen = v
			}
		}
		if len(p) > len(maxPaths) {
				maxPaths = p
		}else if len(p) == len(maxPaths) && getTotalRoom(p) < getTotalRoom(maxPaths) {
			maxPaths = p
		}

	}
	if farm.NumAnts < len(minPathLen)-2 {
		optimalPaths = append(optimalPaths, minPathLen)
	} else {
		optimalPaths = maxPaths
	}
	for _, path := range optimalPaths {
		var room Room
		var p Path
		for _, ch := range path {
			room = farm.Rooms[farm.GetIndexbyName(ch)]
			p.Rooms = append(p.Rooms, room)
		}
		p.RoomNbr = len(p.Rooms)
		farm.Paths = append(farm.Paths, p)
	}
}

func getTotalRoom(paths [][]string) int {
	var count int
	for _, v := range paths {
		count += len(v) - 2

	}
	return count
}

func (farm *Farm) FilterPAths(res chan [][]string, paths [][]string, p []string) {
	var optimalPaths [][]string
	optimalPaths = append(optimalPaths, p)
	for _, r := range paths {
		if farm.isOptimal(p, r, optimalPaths) {
			optimalPaths = append(optimalPaths, r)
		}
	}
	res <- optimalPaths
}

func (farm *Farm) isOptimal(path1 []string, path2 []string, optimalPaths [][]string) bool {
	if reflect.DeepEqual(path1, path2) {
		return false
	}
	for _, v := range path1 {
		if v == farm.Start || v == farm.End {
			continue
		}
		for _, r := range path2 {
			if r == v || farm.isInPath(optimalPaths, r) {
				return false
			}
		}
	}
	return true
}

func (farm *Farm) isInPath(paths [][]string, room string) bool {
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

func (f *Farm) Dispatching() {
	index := 1

	nbrAnt := f.NumAnts
	f.Paths[0].AntNbr++
	nbrAnt--
	name := "L" + strconv.Itoa(index)

	f.Paths[0].AntNameList = append(f.Paths[0].AntNameList, name)
	index++
	for nbrAnt > 0 {
		for i := 0; i < len(f.Paths); i++ {
			if i+1 < len(f.Paths) && (f.Paths[i].AntNbr+f.Paths[i].RoomNbr) > (f.Paths[i+1].AntNbr+f.Paths[i+1].RoomNbr) {
				continue
			}

			if i == len(f.Paths)-1 && (f.Paths[i].AntNbr+f.Paths[i].RoomNbr) > (f.Paths[0].AntNbr+f.Paths[0].RoomNbr) && nbrAnt > 0 {
				i = 0
			}
			if nbrAnt > 0 {
				f.Paths[i].AntNbr++
				nbrAnt--
				named := "L" + strconv.Itoa(index)
				f.Paths[i].AntNameList = append(f.Paths[i].AntNameList, named)

				index++
			}
		}
	}
}

func (f *Farm) MoveAnts() {
	antCount := f.NumAnts
	for antCount > 0 {

		for i, path := range f.Paths {
			for j := len(path.Rooms) - 1; j > 0; j-- {
				if j+1 <= len(path.Rooms)-1 && f.Paths[i].Rooms[j].Occupied {
					f.Paths[i].Rooms[j+1].OccupiedBy = f.Paths[i].Rooms[j].OccupiedBy
					f.Paths[i].Rooms[j].OccupiedBy = ""
					f.Paths[i].Rooms[j].Occupied = false
					f.Paths[i].Rooms[j+1].Occupied = true
				}
				if j == len(path.Rooms)-1 && f.Paths[i].Rooms[j].Occupied {
					antCount--
					f.Paths[i].Rooms[j].Occupied = false
					f.Paths[i].Rooms[j].OccupiedBy = ""
				}
			}
		}
		f.ReleaseAnt()
		f.PrintState()
	}
}

func (f *Farm) ReleaseAnt() {
	for i := range f.Paths {
		if len(f.Paths[i].AntNameList) > 0 {

			rAnt := f.NumAnts - f.remainingAnts() + 1
			f.Paths[i].AntNameList[0] = fmt.Sprintf("L%v", rAnt)
			f.Paths[i].Rooms[1].OccupiedBy = f.Paths[i].AntNameList[0]
			f.Paths[i].AntNameList = f.Paths[i].AntNameList[1:]
			f.Paths[i].Rooms[1].Occupied = true
		}
	}
}

func (f *Farm) remainingAnts() int {
	var count int
	for _, v := range f.Paths {
		count += len(v.AntNameList)
	}
	return count
}

func (f *Farm) PrintState() {

	for j, path := range f.Paths {
		for i := len(path.Rooms) - 1; i > 0; i-- {
			if f.Paths[j].Rooms[i].Occupied {
				fmt.Printf("%v-%v", f.Paths[j].Rooms[i].OccupiedBy, f.Paths[j].Rooms[i].Name)
				fmt.Print(" ")
			}

		}

	}
	fmt.Println()
}

func (farm *Farm) Validate() error {
	if farm.End == "" {
		return fmt.Errorf("error: no end room")
	}
	if farm.Start == "" {
		return fmt.Errorf("error: no start room")
	}
	return nil
}
