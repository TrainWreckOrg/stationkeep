package main

import (
	"fmt"
	"kaawan/stationkeep/core"
	"kaawan/stationkeep/progressBar"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const COROUTINE_SUBGROUPS int = 8

func main() {
	var y, m, d int
	var err error

	var progName string = strings.Split(os.Args[0], "\\")[len(strings.Split(os.Args[0], "\\"))-1]

	// Check for CLI args
	if len(os.Args[1:]) == 0 {
		y, _, d = time.Now().Date()
		m = int(time.Now().Month())
	} else if os.Args[1] == "help" {
		fmt.Printf("usage, provide a date in the format `%s d m` or `%s d m yyyy`.\nif no date is provided, this will use today's date\n", progName, progName)
		os.Exit(0)
	} else if len(os.Args[1:]) == 2 {
		y = time.Now().Year()
		d, err = strconv.Atoi(os.Args[1])
		if err != nil {
			fmt.Printf("invalid argument: %s is not a parsable number\n", os.Args[1])
			os.Exit(1)
		}
		m, err = strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Printf("invalid argument: %s is not a parsable number\n", os.Args[2])
			os.Exit(1)
		}
	} else if len(os.Args[1:]) == 3 {
		d, err = strconv.Atoi(os.Args[1])
		if err != nil {
			fmt.Printf("invalid argument: %s is not a parsable number\n", os.Args[1])
			os.Exit(1)
		}
		m, err = strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Printf("invalid argument: %s is not a parsable number\n", os.Args[2])
			os.Exit(1)
		}
		y, err = strconv.Atoi(os.Args[3])
		if err != nil {
			fmt.Printf("invalid argument: %s is not a parsable number\n", os.Args[3])
			os.Exit(1)
		}
	}

	start := time.Now()

	var filenames []string

	// Load the config file
	err = core.LoadConfigs()
	if err != nil {
		panic(err)
	}

	urls := core.GetUrls()

	// Creating the temp folder
	dirname, err := os.MkdirTemp(".", "")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dirname)

	fmt.Printf("Time elapsed while prepping %v\n", time.Since(start))
	lapse := time.Now()

	var progressUI progressBar.ProgressBar = progressBar.CreateBar(48, len(urls))
	progressUI.Label = "Downloading: "
	progressUI.HideCursor()

	fmt.Print(progressUI.ToString())

	// Download the files provided by URLs
	var scattered = core.ScatterArray(COROUTINE_SUBGROUPS, urls)
	for _, subgroup := range scattered {
		var wg1 sync.WaitGroup
		wg1.Add(len(subgroup))
		for _, url := range subgroup {
			go func() {
				defer wg1.Done()
				filename, err := core.Download(dirname, url)
				if err != nil {
					panic(err)
					// fmt.Println(err.Error())
				}
				progressUI.Increment()
				filenames = append(filenames, filename)
				fmt.Printf("%s", progressUI.ToString())
			}()
		}
		wg1.Wait()
	}
	progressUI.ShowCursor()
	fmt.Println()
	fmt.Printf("Time elapsed while downloading: %v\n", time.Since(lapse))
	lapse = time.Now()

	// Do stuff to them
	var events []*core.Event
	var wg2 sync.WaitGroup

	wg2.Add(len(filenames))
	for _, filename := range filenames {
		go func() {
			defer wg2.Done()
			new_events := core.ReadParseRoutine(filename)
			events = slices.Concat(events, new_events)
		}()
	}
	wg2.Wait()

	fmt.Printf("# of events downloaded: %d\n", len(events))
	// Implement some concurrency for filtering
	events = core.FilterEvents(events, y, int(m), d)

	fmt.Printf("# of useful events: %d\n", len(events))

	events = core.SortEvents(events)
	var output string = core.FormatOutput(events, y, int(m), d)
	err = core.PrintToFile(output, y, int(m), d)
	if err != nil {
		panic(err)
	}
	fmt.Printf("time elapsed while doing everything else %v\n", time.Since(lapse))
	fmt.Printf("total time elapsed %v\n", time.Since(start))
}
