package main

import "fmt"

type Meters float64

type Feet float64

type Metres = Meters

func (m Meters) String() string { return fmt.Sprintf("%gm", float64(m)) }

func main() {
	var height Meters = 100
	f := Feet(height)
	fmt.Println(height, f)

	var uk Metres = 2
	fmt.Println(uk, height+uk)
}
