package messaging

import "time"

// Headers the producer adds to every message.
const (
	headerContentType = "content-type"
	headerSource      = "source" // the service that sent the message
)

// Failure policy of the consumer: a message whose handler fails is tried
// handleAttempts times, waiting retryBackoff, then twice that, between tries;
// then it is copied to its topic's dead-letter topic and marked.
const (
	handleAttempts = 3
	retryBackoff   = time.Second
)

// reconnectWait is how long the consumer waits before it joins its group again
// after consuming failed (the brokers were down).
const reconnectWait = 5 * time.Second

// deadLetterSuffix names a topic's dead-letter topic: "game.created" sends its
// failed messages to "game.created.dlt".
const deadLetterSuffix = ".dlt"

// Headers a dead-letter message carries beside the original ones: why it
// failed and where it was read, so it can be inspected and replayed. A replay
// drops every header with headerDLTPrefix and adds headerDLTReplays, how many
// times the message was replayed.
const (
	headerDLTPrefix    = "dlt."
	headerDLTError     = headerDLTPrefix + "error"
	headerDLTTopic     = headerDLTPrefix + "topic"
	headerDLTPartition = headerDLTPrefix + "partition"
	headerDLTOffset    = headerDLTPrefix + "offset"
	headerDLTReplays   = headerDLTPrefix + "replays"
)

// Replay of a dead-letter topic: its place in each partition is committed under
// replayGroup, and it gives up when no message arrives for replayIdle while it
// still expects one.
const (
	replayGroup = "dlt-replay"
	replayIdle  = 10 * time.Second
)
