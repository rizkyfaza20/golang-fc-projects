package greetings

import (
	"errors"
	"fmt"
)

func Hello(name string) (string, error) {
	// If no name provided, return an error
	if name == "" {
		return "", errors.New("name cannot be empty")
	}

	message := fmt.Sprintf("Hello, %v!", name)
	return message, nil
}
