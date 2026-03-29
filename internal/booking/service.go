package booking

type Service struct {
	//dependency injection
	store BookingStore
}

func newService(store BookingStore) *Service {
	return &Service{store}
}

func (s *Service) Book(b Booking) error {
	return s.store.Book(b)
}
