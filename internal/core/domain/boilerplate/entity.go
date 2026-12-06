package boilerplate

// DeadLetter is a message the app failed to handle, set aside so that it is not
// lost.
type DeadLetter struct {
	ID      string // where it waits, for whoever goes to look at it
	Cause   string // why it failed, the last time
	Replays int    // how many times it was already handed to the app again
}
