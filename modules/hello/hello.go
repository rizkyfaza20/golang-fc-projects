package main

import (
	"fmt"

	"example.com/greetings"
)

func main() {
	message := greetings.Hello("Dominika")
	fmt.Println(message)
}
