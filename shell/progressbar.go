package shell

import (
	"fmt"
)

const barsize = 50
const barchar = "#"

// ProgressBar can be used to display the progress of a background
// process on the standard output
type ProgressBar struct {
	state int64  // current progress
	total int64  // total value for progress
	rate  string // the actual progress bar to be printed
	char  string // the fill value for progress bar
}

// NewProgressBar returns an instance of ProgressBar
func NewProgressBar(total int64) ProgressBar {
	return ProgressBar{
		state: 0,
		total: total,
		char:  barchar,
		rate:  "",
	}
}

func (bar *ProgressBar) getPercent() int64 {
	return int64((float32(bar.state) / float32(bar.total)) * 100)
}

// Update updates the state of the progress bar. The value of state is
// an absolute value (comparable to the total value), and not a
// percentage.
func (bar *ProgressBar) Update(state int64) {
	bar.state = state
	oldnbchars := len(bar.rate)
	newnbchars := int((float32(bar.state) / float32(bar.total)) * barsize)
	for i := oldnbchars; i < newnbchars; i++ {
		bar.rate += bar.char
	}
	percent := bar.getPercent()
	fmt.Printf("\r[%-50s]%3d%% %8d/%d", bar.rate, percent, bar.state, bar.total)
}

// Finish terminates the progression of the progress bar.
func (bar *ProgressBar) Finish() {
	fmt.Println()
}
