package main

import (
	"fmt"
)

func main() {
	var pi = 3.1416
	var three = 3
	out := fmt.Sprintf("PI is %d,3 is %d", pi ,three)
	fmt.Println(out)

	out2 := fmt.Sprintf("PI is %v,three is %v,True is %v", pi,three, true)
	fmt.Println(out2)

	profile := &struct {
		Name string
		HP   int
	}{
		Name: "rat",
		HP:   150,
	}
	fmt.Printf("使用'%%+v' %+v\n", profile)
	fmt.Printf("使用'%%#v' %#v\n", profile)
	fmt.Printf("使用'%%T' %T\n", profile)
}