package main

import (
	"errors"
	"fmt"
	"log"
)

func Hello(name string) (string, error) {
	if name == "" {
		return "", errors.New("empty name")
	}

	message := fmt.Sprintf("Hello!, %v. Welcome", name)
	return message, nil
}

func main() {
	message, err := Hello("Tyler")

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(message)

	message2, err2 := Hello("")
	if err2 != nil {
		log.Fatal(err2)
	}
	fmt.Println(message2)
}
