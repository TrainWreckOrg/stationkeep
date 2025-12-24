package core

import (
	"fmt"
	"os"
)

func PrintToFile(output string, y, m, d int) error {
	var outputFileName string = fmt.Sprintf("output/%d%02d%02d.md", y, m, d)
	outputFile, err := os.Create(outputFileName)
	if err != nil {
		fmt.Print("an error occured while creating the file, Printing content instead.\n\n")
		fmt.Println(output)
		return err
	}
	defer outputFile.Close()
	_, err = outputFile.Write([]byte(output))
	if err != nil {
		fmt.Print("an error occured while creating the file, Printing content instead.\n\n")
		fmt.Println(output)
		return err
	}
	return nil
}
