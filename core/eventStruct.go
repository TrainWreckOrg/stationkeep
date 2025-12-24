package core

import (
	"slices"
	"sort"
	"time"
)

type Event struct {
	// Simple struct used to represent an ICS to be as Barebone as possible for usage in Stationkeep
	room  string
	title string
	start time.Time
	end   time.Time
}

func GetEveryRoom(l []*Event) []string {
	// returns every individual room in a slice of Events
	// Dogshit complexity, probably not the best way to do it.
	var out []string
	for _, v := range l {
		if !slices.Contains(out, v.room) {
			out = append(out, v.room)
		}
	}
	sort.Strings(out)
	return out
}

func (e1 Event) SameDate(e2 Event) bool {
	y1, m1, d1 := e1.start.Date()
	y2, m2, d2 := e2.start.Date()
	return (d1 == d2 && m1 == m2 && y1 == y2)
}

func (e Event) IsOnDate(y, m, d int) bool {
	y2, _, d2 := e.start.Date()
	m2 := int(e.start.Month())
	return (y == y2 && m == m2 && d == d2)
}

// sort.Slice(accepted, func(i, j int) bool {
// 	return accepted[i].start.Before(accepted[j].start)
// })
