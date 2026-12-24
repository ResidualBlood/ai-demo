package main

import (
	"fmt"
	"strings"
)

func Greeting(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "world"
	}
	return "hello, " + name
}

func main() {
	fmt.Println(Greeting(""))
}
