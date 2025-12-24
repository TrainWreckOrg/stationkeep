package core

import (
	"fmt"
	"time"
)

func FormatOutput(l []*Event, y, m, d int) string {
	// TODO: use time.format
	var output string = fmt.Sprintf("# Rapport pour le %02d/%02d/%d\n(les temps précisé sont les moments ou les salles sont *occupées*)\n\n", d, m, y)
	var lastRoom string = ""
	var lastStartTime time.Time
	var lastEndTime time.Time
	for _, e := range l {
		if e.room != lastRoom {
			output += fmt.Sprintf("### %s:\n", e.room)
			lastRoom = e.room
			lastStartTime = EPOCH
		}
		if lastStartTime != e.start || lastEndTime != e.end {
			output += fmt.Sprintf("- %02dh%02d-%02dh%02d (%s)\n", e.start.Hour(), e.start.Minute(), e.end.Hour(), e.end.Minute(), e.title)
			lastStartTime = e.start
			lastEndTime = e.end
		}

	}
	now := time.Now()
	output += fmt.Sprintf("\nrapport généré le %02d/%02d/%d à %02dh%02d.\n", now.Day(), now.Month(), now.Year(), now.Hour(), now.Minute())
	return output
}
