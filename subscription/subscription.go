// 2025 TabDock: darui3018823 All rights reserved.
// All works created by darui3018823 associated with this repository are the intellectual property of darui3018823.
// Packages and other third-party materials used in this repository are subject to their respective licenses and copyrights.

// Package subscription manages subscription data and billing updates.
package subscription

import (
	"database/sql"
	"encoding/json"
	"log"
	"strings"
	"time"
)

// Subscription represents a stored subscription entry.
type Subscription struct {
	ID              int64           `json:"id"`
	UserID          string          `json:"userId"`
	ServiceName     string          `json:"serviceName"`
	PlanName        string          `json:"planName"`
	Amount          float64         `json:"amount"`
	Currency        string          `json:"currency"`
	BillingCycle    string          `json:"billingCycle"`
	PaymentMethod   string          `json:"paymentMethod"`
	PaymentDetails  json.RawMessage `json:"paymentDetails"`
	NextPaymentDate time.Time       `json:"nextPaymentDate"`
	Status          string          `json:"status"`
	CreatedAt       time.Time       `json:"createdAt"`
	UpdatedAt       time.Time       `json:"updatedAt"`
}

// RenewalResult reports a renewed payment date.
type RenewalResult struct {
	ID           int64  `json:"id"`
	ServiceName  string `json:"serviceName"`
	PreviousDate string `json:"previousDate"`
	NextDate     string `json:"nextDate"`
	BillingCycle string `json:"billingCycle"`
}

// PaymentDetails contains method-specific metadata.
type PaymentDetails struct {
	CardLastFour string `json:"cardLastFour,omitempty"`
	PaypalEmail  string `json:"paypalEmail,omitempty"`
	MethodName   string `json:"methodName,omitempty"`
	Label        string `json:"label,omitempty"`
}

// SubscriptionDB handles subscription persistence.
//
//revive:disable-next-line:exported
type SubscriptionDB struct {
	db *sql.DB
}

// NewSubscriptionDB creates a SubscriptionDB wrapper.
func NewSubscriptionDB(db *sql.DB) *SubscriptionDB {
	return &SubscriptionDB{db: db}
}

// addMonths moves t by whole months, clamping to the last day of shorter months.
func addMonths(t time.Time, months int) time.Time {
	first := time.Date(t.Year(), t.Month()+time.Month(months), 1, 0, 0, 0, 0, t.Location())
	lastDay := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(t.Day(), lastDay)-1)
}

// paymentDateAfter returns the payment date the given number of cycles after start.
// Counting from start keeps a month-end day from drifting across short months.
func paymentDateAfter(start time.Time, billingCycle string, cycles int) (time.Time, bool) {
	switch strings.ToLower(billingCycle) {
	case "monthly":
		return addMonths(start, cycles), true
	case "yearly":
		return addMonths(start, 12*cycles), true
	case "weekly":
		return start.AddDate(0, 0, 7*cycles), true
	case "daily":
		return start.AddDate(0, 0, cycles), true
	default:
		return time.Time{}, false
	}
}

// billingLocation is the timezone whose calendar day decides whether a payment is overdue.
var billingLocation = time.FixedZone("JST", 9*60*60)

// dateOnly drops the time and offset, keeping the calendar date t was written with.
func dateOnly(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// startOfBillingDay returns today's date in billingLocation as midnight UTC,
// which is how date-only payment dates are stored.
func startOfBillingDay(now time.Time) time.Time {
	return dateOnly(now.In(billingLocation))
}

// RenewOverduePayments advances subscriptions whose payment date is before today.
// Payments due today are left alone so they stay visible until the day is over.
func (s *SubscriptionDB) RenewOverduePayments(userID string, now time.Time) ([]RenewalResult, error) {
	today := startOfBillingDay(now)

	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && rollbackErr != sql.ErrTxDone {
			log.Printf("Failed to rollback transaction: %v", rollbackErr)
		}
	}()

	rows, err := tx.Query(`
                SELECT id, service_name, billing_cycle, next_payment_date
                FROM subscriptions
                WHERE user_id = ?
                  AND status = 'active'
                  AND next_payment_date < ?
        `, userID, today)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Printf("Failed to close rows: %v", err)
		}
	}()

	var results []RenewalResult

	for rows.Next() {
		var sub Subscription
		err := rows.Scan(
			&sub.ID,
			&sub.ServiceName,
			&sub.BillingCycle,
			&sub.NextPaymentDate,
		)
		if err != nil {
			return nil, err
		}

		startDate := dateOnly(sub.NextPaymentDate)
		nextDate := startDate
		var ok bool
		// Loop until the next payment date is today or later
		for cycles := 1; nextDate.Before(today); cycles++ {
			nextDate, ok = paymentDateAfter(startDate, sub.BillingCycle, cycles)
			if !ok {
				// Stop if we have an invalid billing cycle to prevent infinite loops
				break
			}
		}

		// If we failed to calculate a valid future date, skip this subscription
		if !ok {
			continue
		}

		// Update existing subscription: set next payment date and updated_at
		_, err = tx.Exec(`
			UPDATE subscriptions 
			SET next_payment_date = ?, updated_at = ? 
			WHERE id = ?
		`, nextDate, now, sub.ID)
		if err != nil {
			return nil, err
		}

		results = append(results, RenewalResult{
			ID:           sub.ID,
			ServiceName:  sub.ServiceName,
			PreviousDate: sub.NextPaymentDate.Format("2006-01-02"),
			NextDate:     nextDate.Format("2006-01-02"),
			BillingCycle: sub.BillingCycle,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return results, nil
}

// Create inserts a new subscription.
func (s *SubscriptionDB) Create(sub *Subscription) error {
	query := `
		INSERT INTO subscriptions (
			user_id, service_name, plan_name, amount, currency,
			billing_cycle, payment_method, payment_details, next_payment_date, status
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	result, err := s.db.Exec(
		query,
		sub.UserID,
		sub.ServiceName,
		sub.PlanName,
		sub.Amount,
		sub.Currency,
		sub.BillingCycle,
		sub.PaymentMethod,
		sub.PaymentDetails,
		sub.NextPaymentDate,
		"active",
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	sub.ID = id
	return nil
}

// GetByUserID returns active subscriptions for a user.
func (s *SubscriptionDB) GetByUserID(userID string) ([]Subscription, error) {
	query := `
		SELECT id, user_id, service_name, plan_name, amount, currency,
			   billing_cycle, payment_method, payment_details, next_payment_date,
			   status, created_at, updated_at
		FROM subscriptions
		WHERE user_id = ?
		ORDER BY next_payment_date ASC
	`

	rows, err := s.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Printf("Failed to close rows: %v", err)
		}
	}()

	var subs []Subscription
	for rows.Next() {
		var sub Subscription
		err := rows.Scan(
			&sub.ID,
			&sub.UserID,
			&sub.ServiceName,
			&sub.PlanName,
			&sub.Amount,
			&sub.Currency,
			&sub.BillingCycle,
			&sub.PaymentMethod,
			&sub.PaymentDetails,
			&sub.NextPaymentDate,
			&sub.Status,
			&sub.CreatedAt,
			&sub.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		subs = append(subs, sub)
	}
	return subs, nil
}

// GetUpcoming returns active subscriptions due soon.
func (s *SubscriptionDB) GetUpcoming(userID string) ([]Subscription, error) {
	query := `
		SELECT id, user_id, service_name, plan_name, amount, currency,
			   billing_cycle, payment_method, payment_details, next_payment_date,
			   status, created_at, updated_at
		FROM subscriptions
		WHERE user_id = ? 
		  AND status = 'active'
		  AND next_payment_date BETWEEN datetime('now') AND datetime('now', '+3 days')
		ORDER BY next_payment_date ASC
	`

	rows, err := s.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Printf("Failed to close rows: %v", err)
		}
	}()

	var subs []Subscription
	for rows.Next() {
		var sub Subscription
		err := rows.Scan(
			&sub.ID,
			&sub.UserID,
			&sub.ServiceName,
			&sub.PlanName,
			&sub.Amount,
			&sub.Currency,
			&sub.BillingCycle,
			&sub.PaymentMethod,
			&sub.PaymentDetails,
			&sub.NextPaymentDate,
			&sub.Status,
			&sub.CreatedAt,
			&sub.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		subs = append(subs, sub)
	}
	return subs, nil
}

// Update modifies an existing subscription.
func (s *SubscriptionDB) Update(sub *Subscription) error {
	query := `
		UPDATE subscriptions
		SET service_name = ?, plan_name = ?, amount = ?, currency = ?,
			billing_cycle = ?, payment_method = ?, payment_details = ?, 
			next_payment_date = ?
		WHERE id = ? AND user_id = ?
	`

	result, err := s.db.Exec(
		query,
		sub.ServiceName,
		sub.PlanName,
		sub.Amount,
		sub.Currency,
		sub.BillingCycle,
		sub.PaymentMethod,
		sub.PaymentDetails,
		sub.NextPaymentDate,
		sub.ID,
		sub.UserID,
	)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// UpdateStatus changes a subscription status.
func (s *SubscriptionDB) UpdateStatus(id int64, userID string, status string) error {
	query := `
		UPDATE subscriptions
		SET status = ?
		WHERE id = ? AND user_id = ?
	`

	result, err := s.db.Exec(query, status, id, userID)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// Delete removes a subscription.
func (s *SubscriptionDB) Delete(id int64, userID string) error {
	query := `
		DELETE FROM subscriptions
		WHERE id = ? AND user_id = ?
	`

	result, err := s.db.Exec(query, id, userID)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
