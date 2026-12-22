package web

import (
	"net/http"
	"summer27nychousing/internal/listing"
)

// Stipend estimates cash available at payment, before tax reconciliation.
type Stipend struct {
	Gross      listing.Cents
	MonthlyPay listing.Cents // take-home pay, excluding the stipend
	Rate       listing.Cents // hundredths of a percent
}

func (p Stipend) Net() listing.Cents { return p.Gross - (p.Gross*p.Rate+5000)/10000 }
func (p Stipend) Gap(s listing.Settings) listing.Cents {
	return max(0, (s.Budget*listing.Cents(s.Months)+1)/2-p.Net())
}

// Split the one-time payout across billing months, rounding to cents.
func (p Stipend) Allocation(months int) listing.Cents {
	n := listing.Cents(months)
	return (p.Net() + n/2) / n
}

func (p Stipend) Left(months int, share listing.Cents) listing.Cents {
	return p.MonthlyPay + p.Allocation(months) - share
}

func (p Stipend) AtBudget(s listing.Settings) listing.Cents {
	return p.Left(s.Months, (s.Budget+1)/2)
}

func (s *server) saveStipend(w http.ResponseWriter, r *http.Request) {
	user := s.user(r)
	if user == "" {
		http.Error(w, "Sign in first", http.StatusUnauthorized)
		return
	}
	gross, e1 := amount(r.PostForm.Get("gross"))
	rate, e2 := amount(r.PostForm.Get("rate"))
	pay, e3 := amount(r.PostForm.Get("pay"))
	if e1 != nil || e2 != nil || e3 != nil || rate > 10000 || r.PostForm.Get("rate") == "" {
		http.Error(w, "Check your monthly pay, stipend and withholding percentage.", http.StatusUnprocessableEntity)
		return
	}
	if err := s.db.SaveState(r.Context(), "stipend/"+user, Stipend{Gross: gross, Rate: rate, MonthlyPay: pay}); err != nil {
		failure(w, err)
		return
	}
	http.Redirect(w, r, "/?stipend=open#stipend", http.StatusSeeOther)
}
