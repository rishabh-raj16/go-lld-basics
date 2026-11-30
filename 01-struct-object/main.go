package main

import (
	"errors"
	"fmt"
)

// Structs & Objects
func main() {
	fmt.Println("Structs & Objects")
	// TODO: write the example here
	raj := &Player{
		Name:     "raj",
		JerseyNo: 12,
		Run:      50,
		state:    "Bihar",
		Score:    [3]int{12, 15, 50},
	}
	rahul := Player{
		Name:     "rahul",
		state:    "Maharashtra",
		Run:      100,
		JerseyNo: 21,
		Score:    [3]int{98, 67, 100},
	}
	var p3 Player
	p3.JerseyNo = 32
	p3.Name = "Rohan"
	p3.Run = 87

	fmt.Printf("Name %s %d \n", raj.Name, raj.Run)
	fmt.Printf("Name %s %d \n", rahul.Name, rahul.Run)

	p4 := raj
	p4.Run = 175
	fmt.Printf("Name %s %d \n", p4.Name, p4.Run)
	fmt.Printf("Name %s %d \n", raj.Name, raj.Run)

	fmt.Println("p3 detail", p3)

	p5 := rahul
	p5.Name = "Rishabh"
	p5.Run = 178

	fmt.Println("rahul detail", rahul)
	fmt.Printf("p5 detail %+v \n", p5)

	fmt.Println("comparing p4 and raj", p4 == raj)
	fmt.Println("comparing p5 and rahul", p5 == rahul)

	a := &Player{
		Name:     "raj",
		JerseyNo: 12,
		Run:      50,
		state:    "Bihar",
		Score:    [3]int{12, 15, 50},
	}
	b := &Player{
		Name:     "raj",
		JerseyNo: 12,
		Run:      50,
		state:    "Bihar",
		Score:    [3]int{12, 15, 50},
	}
	fmt.Println("comparing two object with same value", a == b)           // should return false as two object can not be equal even if share same value bcz points to different memory address
	fmt.Println("comparing two object pointer with same value", *a == *b) // should return true bcz it compare by value by value not memory address
	fmt.Println("comparing two object slice", a.Score == b.Score)
	play, err := NewPlayer("Sachin", 14, 145, "", [3]int{})
	if err != nil {
		fmt.Println("error while creating new player", err)
		return
	}
	fmt.Println("new player", play)

}

type Player struct {
	Name     string
	JerseyNo int
	Run      int
	state    string
	Score    [3]int
}

func NewPlayer(name string, jerseyNo int, run int, state string, score [3]int) (*Player, error) {
	if name == "" {
		return nil, errors.New("invalid name")
	}
	if jerseyNo < 0 {
		return nil, errors.New("invalid jersey no")
	}
	if run < 0 {
		return nil, errors.New("invalid run")

	}
	return &Player{
		Name: name, Run: run, JerseyNo: jerseyNo, state: state, Score: score,
	}, nil
}

func (*Player) newFuc(){
	
}
