package core

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func Download(dir, url string) (string, error) {
	// Creating the temp file
	file, err := os.CreateTemp(dir, "*.ics")
	if err != nil {
		return "", err
	}
	defer file.Close()

	// Downloading the .ics data
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// Write the data to the file
	_, err = io.Copy(file, resp.Body)
	if err != nil {
		if err.Error() == "unexpected EOF" {
			return "", fmt.Errorf("a download malfunctioned: unexpected EOF (%s)", url)
		}
		return "", err
	}

	return file.Name(), nil
}

func ScatterArray(amount int, original_slice []string) [][]string {
	var output [][]string = make([][]string, amount)
	for v, k := range original_slice {
		var wich = (v % amount)
		output[wich] = append(output[(wich)], k)
	}
	return output
}
