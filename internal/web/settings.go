package web

import (
	"net/http"
	"strconv"

	"summer27nychousing/internal/listing"
)

func (s *server) saveSettings(w http.ResponseWriter, r *http.Request) {
	if s.user(r) == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	f := r.PostForm
	budget, e1 := amount(f.Get("budget"))
	beds, e2 := strconv.Atoi(f.Get("bedrooms"))
	months, e3 := strconv.Atoi(f.Get("months"))
	stay := listing.Window{Start: f.Get("start"), End: f.Get("end")}
	if e1 != nil || e2 != nil || e3 != nil || budget <= 0 || beds < 0 || beds > 99 || months < 1 || months > 24 || stay.Nights() < 1 {
		http.Error(w, "Check your dates, monthly budget, bedrooms and number of months.", http.StatusUnprocessableEntity)
		return
	}
	settings := listing.Settings{Stay: stay, Budget: budget, Bedrooms: beds, Months: months}
	for i := range settings.Offices {
		prefix := strconv.Itoa(i)
		point, err := pin(f, prefix)
		if err != nil {
			http.Error(w, "Pin both office addresses in Manhattan before saving.", http.StatusUnprocessableEntity)
			return
		}
		office := &settings.Offices[i]
		office.Point = point
		office.Address = f.Get(prefix + "address")
		office.Name = f.Get(prefix + "name")
		if office.Name == "" || len(office.Name) > 60 {
			http.Error(w, "Give each office a short name.", http.StatusUnprocessableEntity)
			return
		}
	}
	if err := s.db.SaveSettings(r.Context(), settings); err != nil {
		failure(w, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
