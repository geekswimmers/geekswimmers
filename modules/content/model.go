package content

import "time"

type Quote struct {
	Sequence int64
	Quote    string
	Author   string
}

type ServiceUpdate struct {
	ID        int64
	Title     string
	Content   string
	Published time.Time
}
