package value_objects

type Status int

const (
	StatusActive Status = iota
	StatusInactive
	StatusSuspended
)

var Statuses = map[Status]string{
	StatusActive:    "status_active",
	StatusInactive:  "status_inactive",
	StatusSuspended: "status_suspended",
}

func (s Status) String() string {
	return Statuses[s]
}
