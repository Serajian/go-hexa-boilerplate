package generate

import "github.com/google/uuid"

func TraceID() string {
	return uuid.New().String()
}
