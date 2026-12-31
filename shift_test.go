// 2025 TabDock: darui3018823 All rights reserved.
// All works created by darui3018823 associated with this repository are the intellectual property of darui3018823.
// Packages and other third-party materials used in this repository are subject to their respective licenses and copyrights.

package main

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tabdock/schedule"
)

func openTestDB(t *testing.T, schema string) *sql.DB {
	t.Helper()
	conn, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	conn.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = conn.Close() })
	if _, err := conn.Exec(schema); err != nil {
		t.Fatal(err)
	}
	return conn
}

func TestDeleteAllShiftsForUserRemovesCalendarEntries(t *testing.T) {
	prevDB, prevShiftDB := db, shiftDB
	t.Cleanup(func() { db, shiftDB = prevDB, prevShiftDB })

	db = openTestDB(t, `CREATE TABLE users (id TEXT, username TEXT);
		INSERT INTO users VALUES ('1', 'alice'), ('2', 'bob')`)
	shiftDB = openTestDB(t, `CREATE TABLE shifts (user_id TEXT);
		INSERT INTO shifts VALUES ('1'), ('2')`)
	schedConn := openTestDB(t, `CREATE TABLE schedules (user_id TEXT, title TEXT);
		INSERT INTO schedules VALUES
			('1', '[シフト] alice: cafe'), ('1', 'dentist'), ('2', '[シフト] bob: cafe')`)

	if err := deleteAllShiftsForUser("alice", schedule.NewScheduleDB(schedConn)); err != nil {
		t.Fatal(err)
	}

	count := func(conn *sql.DB, query string) int {
		t.Helper()
		var n int
		if err := conn.QueryRow(query).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := count(shiftDB, `SELECT COUNT(*) FROM shifts WHERE user_id = '1'`); n != 0 {
		t.Errorf("alice still has %d shifts", n)
	}
	if n := count(schedConn, `SELECT COUNT(*) FROM schedules WHERE title = '[シフト] alice: cafe'`); n != 0 {
		t.Errorf("alice still has %d calendar entries for shifts", n)
	}
	if n := count(schedConn, `SELECT COUNT(*) FROM schedules`); n != 2 {
		t.Errorf("schedules left = %d, want alice's own entry and bob's shift", n)
	}
}

func TestHandleShiftPostKeepsEarlierBatches(t *testing.T) {
	prevDB, prevShiftDB := db, shiftDB
	t.Cleanup(func() { db, shiftDB = prevDB, prevShiftDB })
	t.Setenv("ALLOW_HEADER_AUTH_FALLBACK", "true")

	db = openTestDB(t, `CREATE TABLE users (id TEXT, username TEXT); INSERT INTO users VALUES ('1', 'alice')`)
	shiftDB = openTestDB(t, `CREATE TABLE shifts (user_id TEXT, date TEXT, start_time TEXT, end_time TEXT, location TEXT, description TEXT)`)
	schedConn := openTestDB(t, `CREATE TABLE schedules (id INTEGER PRIMARY KEY, user_id TEXT, title TEXT, date TEXT, time TEXT,
		end_time TEXT, location TEXT, description TEXT, attachment TEXT, embed_map TEXT)`)

	for _, date := range []string{"2026-12-30", "2026-12-31"} {
		req := httptest.NewRequest(http.MethodPost, "/api/shift",
			strings.NewReader(`[{"date":"`+date+`","time":"09:00","endTime":"17:00"}]`))
		req.RemoteAddr = "127.0.0.1:1234"
		req.Header.Set("X-Username", "alice")
		rec := httptest.NewRecorder()
		handleShift(rec, req, schedule.NewScheduleDB(schedConn))
		if rec.Code != http.StatusCreated {
			t.Fatalf("POST %s: status %d: %s", date, rec.Code, rec.Body)
		}
	}

	var n int
	if err := schedConn.QueryRow(`SELECT COUNT(DISTINCT date) FROM schedules`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("calendar has shifts on %d days, want 2", n)
	}
}
