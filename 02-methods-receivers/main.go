package main

import "fmt"

// Methods & Receivers
func main() {
	fmt.Println("Methods & Receivers")
	// TODO: write the example here
	p1:=&Player{
		Name: "Raj",
		Age: 27,
		Run: 30,
		TotalRun: 30,
	}
	fmt.Println("Total run of p1 before",p1.TotalRun)

	p1.AddRun(50)
	fmt.Println("Total run of p1 after 1st add",p1.TotalRun)

	p1.increaseRun(30)
	fmt.Println("Total run of p1 after 2nd increase",p1.TotalRun)
	fmt.Println("p1 object",p1)
	var p2 *Player
	p2.AddRun(30) // will break as p2 is not initialised

	
}

type Player struct{
	Name string
	Run int 
	Age int
	TotalRun int
}

func (p *Player) AddRun(run int){
	p.Run=run
	p.TotalRun+=run
}
func (p Player)increaseRun(run int){
	p.TotalRun+=run
}
