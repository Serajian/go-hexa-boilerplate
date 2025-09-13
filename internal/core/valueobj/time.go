package valueobj

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"boilerplate/pkg/apperror"
)

type Time time.Time

func (t *Time) UnmarshalJSON(b []byte) error {
	var ts int64
	if err := json.Unmarshal(b, &ts); err != nil {
		return fmt.Errorf(
			"%w: timestamp must be an integer (unix seconds)",
			apperror.ErrInvalidInput,
		)
	}
	*t = Time(time.Unix(ts, 0))
	return nil
}

func (t *Time) MarshalJSON() ([]byte, error) {
	ts := time.Time(*t).Unix()
	return json.Marshal(ts)
}

func (t *Time) Scan(value interface{}) error {
	timeVal, ok := value.(time.Time)
	if !ok {
		return fmt.Errorf("cannot convert %v to time.Time", value)
	}
	*t = Time(timeVal)
	return nil
}

func (t *Time) Value() (driver.Value, error) {
	return time.Time(*t), nil
}

func (t *Time) Unix() int64 {
	return time.Time(*t).Unix()
}

func (t *Time) TT() time.Time {
	return time.Time(*t)
}

func NullableTime(t *Time) interface{} {
	if t == nil {
		return nil
	}
	return t
}
