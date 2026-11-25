package exhaustive

// State is the state of a job.
type State int

// The states of a job.
const (
	Pending State = iota
	Running
	Failed
)

// Label returns a label for s.
func Label(s State) string {
	switch s {
	case Pending:
		return "pending"
	case Running:
		return "running"
	}
	return ""
}
