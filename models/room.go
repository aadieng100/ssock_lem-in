package models

type Room struct {
	Name    string
	X, Y    int
	Link    []Room
	Visited bool
	IsStart, IsEnd bool
	OccupiedBy string
	Occupied bool
}

type Path struct {
	Rooms []Room
	AntNbr int
	RoomNbr int
	AntNameList []string
}
