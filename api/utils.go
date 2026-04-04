package api

import "time"

func (s Session) isExpired() bool {
	return s.Expiry.Before(time.Now())
}
