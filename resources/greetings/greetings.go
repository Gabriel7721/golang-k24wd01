package greetings

import (
	"errors"
	"fmt"
	"math/rand"
)

func Hello(name string) (string, error) {
	if name == "" {
		return name, errors.New("Please Input Name.")
	}

	messages := fmt.Sprintf(randomFormat(), name)
	return messages, nil
}

func randomFormat() string {
	formats := []string{
		"Hi, %v, Welcome Home",
		"Greeting Mr, %v",
		"Hail, %v, My Majesty",
	}

	return formats[rand.Intn(len(formats))]
}

func Hellos(names []string) (map[string]string, error) {
	messages := make(map[string]string)

	for _, name := range names {
		message, err := Hello(name)
		if err != nil {
			return nil, err
		}
		messages[name] = message
	}
	return messages, nil
}
