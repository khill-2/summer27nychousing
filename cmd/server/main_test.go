package main

import "testing"

func TestProductionRequiresDatabase(t *testing.T) {
	t.Setenv("VERCEL_ENV", "production")
	t.Setenv("TRACKER_SAMPLE", "1")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("PORT", "unused")
	if err := run(); err == nil || err.Error() != "PORT and DATABASE_URL are required" {
		t.Fatalf("expected missing production database error, got %v", err)
	}
}
