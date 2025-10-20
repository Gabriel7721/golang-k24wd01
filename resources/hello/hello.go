package main

import (
	"fmt"
	"log"

	"example.com/greetings"
)

func main() {
	log.SetPrefix("Output Greetings here:")
	log.SetFlags(0)

	names := []string{"Donald Trump", "Joe Biden", "Laden"}

	messages, err := greetings.Hellos(names)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(messages)
}
