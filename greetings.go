package greetings

import (
	"errors"
	"fmt"
	"math/rand"
)

func Hello(name string) (string, error) {
	if name == "" {
		return "", errors.New("name is empty")
	}
	message := fmt.Sprintf(randomhello(), name)
	return message, nil
}

func Hellos(names []string) (map[string]string, error) {
	message1 := make(map[string]string)
	for _, name := range names {
		message, errr := Hello(name)
		if errr != nil {
			return nil, errr
		}
		message1[name] = message
	}
	return message1, nil
}

func randomhello() string {
	formathello := [...]string{
		"Hi there! %v",
		"Hey there! %v",
		"Hello there! %v",
	}
	return formathello[rand.Intn(len(formathello))]
}

// thee
