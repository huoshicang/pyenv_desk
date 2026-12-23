package progress

// Update describes the progress of a long-running job.
type Update struct {
	Percent       float64 `json:"percent"`
	Label         string  `json:"label,omitempty"`
	Written       int64   `json:"written,omitempty"`
	Total         int64   `json:"total,omitempty"`
	Indeterminate bool    `json:"indeterminate,omitempty"`
}

// Reporter receives progress updates. A nil Reporter discards them.
type Reporter func(Update)

// Report forwards an update when the reporter is set.
func (r Reporter) Report(u Update) {
	if r != nil {
		r(u)
	}
}

// Bytes builds a determinate byte-progress update, or an indeterminate one
// when the total size is unknown.
func Bytes(label string, written, total int64) Update {
	if total <= 0 {
		return Update{Label: label, Written: written, Indeterminate: true}
	}
	p := float64(written) / float64(total) * 100
	if p < 0 {
		p = 0
	}
	if p > 100 {
		p = 100
	}
	return Update{Percent: p, Label: label, Written: written, Total: total}
}
