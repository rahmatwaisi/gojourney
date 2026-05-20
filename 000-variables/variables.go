package main

import "fmt"

var (
	i int = 10
	j int = 10
	k     = 90
)

func variables() {

	var l string = "string"
	m := `multi - 
line another 
string`
	c := "c" // character

	fmt.Println(l, m, c, i, j, k)
}

func main() {
	variables()
}
