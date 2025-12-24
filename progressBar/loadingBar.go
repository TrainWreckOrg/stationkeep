package progressBar

import (
	"fmt"
	"strings"
)

type ProgressBar struct {
	Label           string
	Full_char       string
	full_char_len   int
	Empty_char      string
	empty_char_len  int
	total_char_len  int
	percentage      int
	tasks_len       int
	tasks_completed int
}

func (p ProgressBar) GetPercentage() int {
	return p.percentage
}

func (p ProgressBar) HideCursor() {
	fmt.Print("\033[?25l")
}

func (p ProgressBar) ShowCursor() {
	fmt.Print("\033[?25h")
}

func (p *ProgressBar) Increment() {
	p.tasks_completed++
	if p.tasks_completed == p.tasks_len {
		p.percentage = 100
		p.full_char_len = p.total_char_len
		p.empty_char_len = 0
	} else {
		p.percentage = p.tasks_completed * 100 / p.tasks_len
		p.full_char_len = p.tasks_completed * p.total_char_len / p.tasks_len
		p.empty_char_len = p.total_char_len - p.full_char_len
	}
}

func (p ProgressBar) ToString() string {
	var fullBar string = strings.Repeat(p.Full_char, p.full_char_len)
	var emptyBar string = strings.Repeat(p.Empty_char, p.empty_char_len)
	var extraSpace string = " "
	if p.percentage == 100 {
		extraSpace = ""
	}
	return fmt.Sprintf("\r%s[%s%s] %s%02d%%", p.Label, fullBar, emptyBar, extraSpace, p.percentage)
}

func CreateBar(bar_len, tasks_len int) ProgressBar {
	return ProgressBar{
		Label:           "",
		Full_char:       "#",
		full_char_len:   0,
		Empty_char:      " ",
		empty_char_len:  bar_len,
		total_char_len:  bar_len,
		percentage:      0,
		tasks_len:       tasks_len,
		tasks_completed: 0,
	}
}

func CreateBarCustomChar(bar_len, tasks_len int, full_char, empty_char, label string) ProgressBar {
	return ProgressBar{
		Label:           label,
		Full_char:       full_char,
		full_char_len:   0,
		Empty_char:      empty_char,
		empty_char_len:  bar_len,
		total_char_len:  bar_len,
		percentage:      0,
		tasks_len:       tasks_len,
		tasks_completed: 0,
	}
}
