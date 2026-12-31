// 2025 TabDock: darui3018823 All rights reserved.
// All works created by darui3018823 associated with this repository are the intellectual property of darui3018823.
// Packages and other third-party materials used in this repository are subject to their respective licenses and copyrights.

package subscription

import (
	"database/sql"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

const (
	monthly = "monthly"
	jan31   = "2027-01-31"
	leapDay = "2028-02-29"
)

func TestRenewOverduePayments(t *testing.T) {
	date := func(month time.Month, day int) time.Time {
		return time.Date(2026, month, day, 0, 0, 0, 0, time.UTC)
	}
	// 2026-12-30 21:00 JST
	evening := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		due  time.Time
		now  time.Time
		want time.Time
	}{
		{"due today stays", date(12, 30), evening, date(12, 30)},
		{"due tomorrow stays", date(12, 31), evening, date(12, 31)},
		{"due yesterday advances", date(12, 29), evening, time.Date(2027, 1, 29, 0, 0, 0, 0, time.UTC)},
		{"several missed cycles stop at today", date(10, 30), evening, date(12, 30)},
		// 2026-12-31 00:30 JST, still 12-30 in UTC
		{"day rolls over in JST", date(12, 30), time.Date(2026, 12, 30, 15, 30, 0, 0, time.UTC), time.Date(2027, 1, 30, 0, 0, 0, 0, time.UTC)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, err := sql.Open("sqlite", ":memory:")
			if err != nil {
				t.Fatal(err)
			}
			db.SetMaxOpenConns(1)
			t.Cleanup(func() { _ = db.Close() })

			if _, err := db.Exec(`CREATE TABLE subscriptions (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				user_id TEXT NOT NULL, service_name TEXT NOT NULL, plan_name TEXT NOT NULL,
				amount REAL NOT NULL, currency TEXT NOT NULL, billing_cycle TEXT NOT NULL,
				payment_method TEXT NOT NULL, payment_details TEXT,
				next_payment_date DATETIME NOT NULL, status TEXT NOT NULL,
				created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
				updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
			)`); err != nil {
				t.Fatal(err)
			}

			subDB := &SubscriptionDB{db: db}
			if err := subDB.Create(&Subscription{
				UserID: "u1", ServiceName: "svc", BillingCycle: monthly, NextPaymentDate: tt.due,
			}); err != nil {
				t.Fatal(err)
			}

			if _, err := subDB.RenewOverduePayments("u1", tt.now); err != nil {
				t.Fatal(err)
			}

			var got time.Time
			if err := db.QueryRow(`SELECT next_payment_date FROM subscriptions`).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if !got.Equal(tt.want) {
				t.Errorf("next payment = %s, want %s", got.Format(time.DateOnly), tt.want.Format(time.DateOnly))
			}
		})
	}
}

func TestDecodeSubscriptionBodyKeepsCalendarDate(t *testing.T) {
	want := time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)
	for _, in := range []string{"2026-12-30", "2026-12-30T00:00:00Z", "2026-12-30T00:00:00+09:00", "2026-12-30T22:00:00-05:00"} {
		req := httptest.NewRequest("POST", "/", strings.NewReader(`{"nextPaymentDate":"`+in+`"}`))
		sub, err := decodeSubscriptionBody(req)
		if err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if !sub.NextPaymentDate.Equal(want) {
			t.Errorf("%s decoded to %s, want %s", in, sub.NextPaymentDate, want)
		}
	}
}

func TestPaymentDateAfter(t *testing.T) {
	tests := []struct {
		start  string
		cycle  string
		cycles int
		want   string
	}{
		{jan31, monthly, 1, "2027-02-28"},
		{"2028-01-31", monthly, 1, leapDay},
		{jan31, monthly, 2, "2027-03-31"},
		{"2026-12-31", monthly, 1, jan31},
		{"2027-01-15", monthly, 1, "2027-02-15"},
		{leapDay, "yearly", 1, "2029-02-28"},
		{leapDay, "yearly", 4, "2032-02-29"},
		{"2026-12-28", "weekly", 1, "2027-01-04"},
		{"2026-12-31", "daily", 1, "2027-01-01"},
	}
	for _, tt := range tests {
		start, err := time.Parse(time.DateOnly, tt.start)
		if err != nil {
			t.Fatal(err)
		}
		got, ok := paymentDateAfter(start, tt.cycle, tt.cycles)
		if !ok || got.Format(time.DateOnly) != tt.want {
			t.Errorf("%s %s x%d = %s, want %s", tt.start, tt.cycle, tt.cycles, got.Format(time.DateOnly), tt.want)
		}
	}
}
