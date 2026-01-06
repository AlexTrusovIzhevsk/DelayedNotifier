package bl

import (
	"time"
)

func ReadTime(timeString string) (*time.Time, error) {
	layout := "2006-01-02 15:04:05"
	parsedTime, err := time.Parse(layout, timeString)
	if err != nil {
		return nil, err
	}
	return &parsedTime, nil
}
