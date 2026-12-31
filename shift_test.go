// 2025 TabDock: darui3018823 All rights reserved.
// All works created by darui3018823 associated with this repository are the intellectual property of darui3018823.
// Packages and other third-party materials used in this repository are subject to their respective licenses and copyrights.

package main

import (
	"database/sql"
	"testing"

	"tabdock/schedule"
)

func TestDeleteAllShiftsForUserRemovesCalendarEntries(t *testing.T) {
	open := func(schema string) *sql.DB {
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

	prevDB, prevShiftDB := db, shiftDB
	t.Cleanup(func() { db, shiftDB = prevDB, prevShiftDB })

	db = open(`CREATE TABLE users (id TEXT, username TEXT);
		INSERT INTO users VALUES ('1', 'alice'), ('2', 'bob')`)
	shiftDB = open(`CREATE TABLE shifts (user_id TEXT);
		INSERT INTO shifts VALUES ('1'), ('2')`)
	schedConn := open(`CREATE TABLE schedules (user_id TEXT, title TEXT);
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
