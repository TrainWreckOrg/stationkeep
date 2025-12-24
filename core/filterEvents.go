package core

import (
	"slices"
	"sort"
)

func FilterEvents(l []*Event, y, m, d int) []*Event {
	// Filter events based on wether or not they are at the correct date, in a room in 3IA, and not a duplicate.
	var accepted []*Event

	for _, e := range l {
		if e.IsOnDate(y, m, d) && slices.Contains(wantedRooms, e.room) && !slices.Contains(accepted, e) {
			accepted = append(accepted, e)
		}
	}
	return accepted
}

func SortEvents(l []*Event) []*Event {
	sort.Slice(l, func(i, j int) bool {
		if l[i].room != l[j].room {
			return l[i].room < l[j].room
		} else {
			return l[i].start.Before(l[j].start)
		}
	})
	return l
}
