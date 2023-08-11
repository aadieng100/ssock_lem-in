package models

type Room struct {
	Name    string
	X, Y    int
	Link    []Room
	Visited bool
	IsStart, IsEnd bool
}

type Path struct {
	Rooms []Room
}
