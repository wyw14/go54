package amount

import "time"

type MoneyEntry struct {
	ID string
	State string
	Priority int
	Enabled bool
	Tags map[string]string
	UpdatedAt time.Time
}

func (e MoneyEntry) Clone() MoneyEntry {
	out := e
	out.Tags = e.Tags
	return out
}

func (e *MoneyEntry) AddTag(key, value string) {
	if e.Tags == nil { e.Tags = make(map[string]string) }
	e.Tags[key] = value
}
