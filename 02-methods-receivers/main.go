package main

import (
	"fmt"
	"log"
)
var playerCount int
// Methods & Receivers
func main() {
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
	// p2.AddRun(30) // will break as p2 is not initialised
	// solution
	if p2==nil {
		p2=&Player{}
	}
	p2.AddRun(30)

	playerMap:=make(map[string]Player)
	playerMap["p1"]=*p1
	playerMap["p2"]=*p2
	//playerMap["p1"].AddRun(20)  // will break as p1 is not a pointer and add run ask for pointer receiver
	p:=playerMap["p1"]

	p.AddRun(20)
	fmt.Println("in map:", playerMap["p1"].TotalRun)
	//now
	 playerMap["p1"]=p
	 fmt.Println("Total run of p1 after 4th add",playerMap["p1"].TotalRun)
// var err error
	 p3,err:=NewPlayer("Ramesh", 30)
	 errorPrint(err)
	 p4,err:=NewPlayer("Raju", 24)
	 errorPrint(err)

	 p3.Score=append(p3.Score,20)
	 p3.Score=append(p3.Score,30)
	 p4.Score=append(p4.Score,20)
	 p4.Score=append(p4.Score,30)

	 fmt.Println("p3 and p4",p3,p4)

	// fmt.Println("equal score check",p3.Score==p4.Score)// can not check two slice
	fmt.Println(" checking p3 and p4 is equal",p3.equalPlayer(p4))
	fmt.Println(" checking p3 and new player is equal",p3.equalPlayer(&Player{}))

	 p5,err:=NewPlayer("Ramesh", 30)
	 errorPrint(err)
	fmt.Println(" checking p3 and p5 is equal",p3.equalPlayer(p5))



	

	
}
 func errorPrint(err error){
	if err!=nil{
		log.Fatal(err)
	}
 }

type Player struct{
	Name string
	Run int 
	Age int
	TotalRun int
	Score []int
}

func (p *Player) AddRun(run int){
	p.Run=run
	p.TotalRun+=run
}
func (p Player)increaseRun(run int){
	p.TotalRun+=run
}
func NewPlayer(name string, age int)(*Player,error){
	if name==""{
		return nil,fmt.Errorf("player name missing")
	}
	if age<0{
		return nil, fmt.Errorf("age can not be negative")
	}
	playerCount++
	return &Player{
		Name: name,
		Age: age,
		Run: 0,
		TotalRun: 0,
		Score: []int{},
	},nil
}

func (p *Player) equalPlayer(other *Player)bool{
	
	if p==nil || other==nil{
		return false
	}
	if p.Name==other.Name && p.Age==other.Age && p.TotalRun== other.TotalRun{
		return true
	}
	return false 
}
