package generate

import (
	"fmt"

	"github.com/google/uuid"
)

func TraceID() string {
	return uuid.New().String()
}

func Error(txt string, err error) error {
	return fmt.Errorf("%s: %w", txt, err)
}
