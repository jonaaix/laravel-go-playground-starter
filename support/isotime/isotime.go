package isotime

import "time"

const layout = "2006-01-02T15:04:05-07:00"

func Of(moment *time.Time) *string {
	if moment == nil {
		return nil
	}

	return new(moment.UTC().Format(layout))
}
