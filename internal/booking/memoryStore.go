package booking

import "errors"

var (
	ErrSeatAlreadyBooked = errors.New("seat is already taken")
)

type MemoryStore struct {
	//seats->booking
	bookings map[string]Booking
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		bookings: map[string]Booking{},
	}
}
func (s *MemoryStore) Book(b Booking) error {
	//acess the map
	if _, exits := s.bookings[b.SeatID]; exits {
		return ErrSeatAlreadyBooked
	}
	s.bookings[b.SeatID] = b
	return nil
}

func (s *MemoryStore) ListBookings(movieID string) []Booking {
	var result []Booking
	for _, b := range s.bookings {
		if b.MovieID == movieID {
			result = append(result, b)
		}
	}
	return result
}
