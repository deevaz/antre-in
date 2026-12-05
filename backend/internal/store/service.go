package store

type Service struct {
	ID             int64  `json:"id"`
	Code           string `json:"code"`
	Name           string `json:"name"`
	Price          int64  `json:"price"`
	DailyQuota     int    `json:"daily_quota"`
	RemainingQuota int    `json:"remaining_quota"`
	Date           string `json:"date"`
}

// sisa kuota nggak disimpan, tapi dihitung dari booking CONFIRMED di tanggal itu
func (s *Store) ListServices(date string) ([]Service, error) {
	rows, err := s.db.Query(`
		SELECT s.id, s.code, s.name, s.price, s.daily_quota, s.daily_quota - COUNT(b.id)
		FROM services s
		LEFT JOIN bookings b ON b.service_id = s.id AND b.booking_date = ? AND b.status = 'CONFIRMED'
		GROUP BY s.id
		ORDER BY s.id`, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	services := []Service{}
	for rows.Next() {
		svc := Service{Date: date}
		if err := rows.Scan(&svc.ID, &svc.Code, &svc.Name, &svc.Price, &svc.DailyQuota, &svc.RemainingQuota); err != nil {
			return nil, err
		}
		services = append(services, svc)
	}
	return services, rows.Err()
}
