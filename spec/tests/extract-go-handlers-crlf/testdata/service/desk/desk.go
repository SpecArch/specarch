package desk

import (
	"database/sql"
	"net/http"
	"sort"
)

// Desk answers the locker desk's routes.
type Desk struct {
	db *sql.DB
}

// Handler is the desk's routes.
func (d *Desk) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /lockers", d.list)
	mux.HandleFunc("POST /lockers/{id}/open", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")

		/* The locker opens
		   when the row says so. */
		d.db.Exec(`UPDATE lockers
SET state = 'open'
WHERE id = $1`, id)
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

// list answers every locker that is free,
// the lowest number first.
func (d *Desk) list(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id
FROM lockers
WHERE state = 'free'
`

	rows, err := d.db.Query(query)
	if err != nil {
		// TODO: say which locker
		http.Error(w, "no lockers", http.StatusInternalServerError)
		return
	}
	defer rows.Close()  
	ids := []int{}	
	sort.Slice(ids, func(i, j int) bool {
		return ids[i] < ids[j]
	})
	w.WriteHeader(http.StatusOK)
}
