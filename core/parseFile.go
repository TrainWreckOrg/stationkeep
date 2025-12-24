package core

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

var EPOCH time.Time = time.Unix(0, 0)

func ParseFile(file *os.File) ([]*Event, error) {
	var scanner bufio.Scanner = *bufio.NewScanner(file)
	var output []*Event
	var currentEvent *Event
	for scanner.Scan() {
		line := scanner.Text()
		// We dont care about descriptions, we skip this line
		if line[0] == ' ' {
			continue
		}
		key, value, found := strings.Cut(line, ":")
		if found {
			switch key {
			case "DTSTART":
				valueAsTime, err := toTime(value)
				if err != nil {
					return nil, fmt.Errorf("wrongly formatted date : %s", value)
				}
				currentEvent.start = valueAsTime
			case "DTEND":
				valueAsTime, err := toTime(value)
				if err != nil {
					return nil, fmt.Errorf("wrongly formatted date : %s", value)
				}
				currentEvent.end = valueAsTime
			case "SUMMARY":
				currentEvent.title = value
			case "LOCATION":
				currentEvent.room = value
			case "BEGIN":
				if value == "VEVENT" {
					currentEvent = &Event{"", "", EPOCH, EPOCH}
				}
			case "END":
				if value == "VEVENT" {
					if currentEvent.start == EPOCH || currentEvent.end == EPOCH {
						return nil, errors.New("missing timestamp")
					}
					output = append(output, currentEvent)
				} else if value == "VCALENDAR" {
					return output, nil
				}
			default:
				continue
			}
		}
	}
	return nil, errors.New("calendar has no end")
}

func toTime(s string) (time.Time, error) {
	o, err := time.Parse("20060102T150405Z", s)
	if err != nil {
		return EPOCH, err
	}
	return o.In(time.Local), nil
}
