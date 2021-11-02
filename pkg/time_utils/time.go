package time_utils

import "time"

func GetUtcNow() time.Time {
	return time.Now().UTC()
}
