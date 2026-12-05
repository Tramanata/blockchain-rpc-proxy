package main

import (
	"errors"
	"fmt"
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

	if err == nil {
		
	}
}
