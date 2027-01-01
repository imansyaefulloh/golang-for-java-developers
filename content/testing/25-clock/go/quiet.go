package notice

import "time"

// Service doesn't disturb customers at night.
type Service struct {
	Now func() time.Time
}

// MaySend says whether customers are awake.
func (s Service) MaySend() bool {
	hour := s.Now().Hour()
	return hour >= 7 && hour < 21
}
