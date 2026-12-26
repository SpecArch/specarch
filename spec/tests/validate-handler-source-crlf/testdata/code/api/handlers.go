package api

// Count answers how many lockers there are.
func Count(aepr *Request) error {
	aepr.WriteResponseAsJSON(200, nil, 12)

	return nil
}

// A line added after the record was taken moves the next function down.

// Ping answers that the service is up.
func Ping(aepr *Request) error {
	return nil
}

// Reset clears the lockers.
func Reset(aepr *Request) error {
	return aepr.Clear()
}
