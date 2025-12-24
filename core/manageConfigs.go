package core

import (
	"encoding/json"
	"io"
	"os"
)

var wantedRooms []string
var urls []string

func LoadConfigs() error {
	// Path is relative to main.go
	roomFile, err := os.Open("configs/wantedRooms.json")
	if err != nil {
		return err
	}
	defer roomFile.Close()

	data, err := io.ReadAll(roomFile)
	if err != nil {
		return err
	}

	wantedRooms = []string{}
	err = json.Unmarshal(data, &wantedRooms)
	if err != nil {
		return err
	}

	urlFile, err := os.Open("configs/urls.json")
	if err != nil {
		return err
	}
	defer urlFile.Close()

	data, err = io.ReadAll(urlFile)
	if err != nil {
		return err
	}
	urls = []string{}
	err = json.Unmarshal(data, &urls)
	if err != nil {
		return err
	}

	return nil
}

func GetWantedRooms() []string {
	return wantedRooms
}

func GetUrls() []string {
	return urls
}
