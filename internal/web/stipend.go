package web

import (
	"net/http"
	"summer27nychousing/internal/listing"
)

// Stipend estimates cash available at payment, before tax reconciliation.
type Stipend struct {
	Gross listing.Cents
	Rate  listing.Cents // hundredths of a percent
}

func (p Stipend) Net() listing.Cents { return p.Gross - (p.Gross*p.Rate+5000)/10000 }
func (p Stipend) Gap(s listing.Settings) listing.Cents {
	return max(0, (s.Budget*listing.Cents(s.Months)+1)/2-p.Net())
}

func (s *server) saveStipend(w http.ResponseWriter, r *http.Request) {
	user := s.user(r)
	if user == "" {
		http.Error(w, "Sign in first", http.StatusUnauthorized)
		return
	}
	gross, e1 := amount(r.PostForm.Get("gross"))
	rate, e2 := amount(r.PostForm.Get("rate"))
	if e1 != nil || e2 != nil || rate > 10000 || r.PostForm.Get("rate") == "" {
		http.Error(w, "Check the stipend and withholding percentage.", http.StatusUnprocessableEntity)
		return
	}
	if err := s.db.SaveState(r.Context(), "stipend/"+user, Stipend{gross, rate}); err != nil {
		failure(w, err)
		return
	}
	http.Redirect(w, r, "/?stipend=open#stipend", http.StatusSeeOther)
}
