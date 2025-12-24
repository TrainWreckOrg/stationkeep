package core

import (
	"os"
)

func ReadParseRoutine(filename string) []*Event {
	file, err := os.Open(filename)
	if err != nil {
		panic(err)
	}

	defer file.Close()

	new_events, err := ParseFile(file)
	if err != nil {
		panic(err)
	}
	return new_events
}
