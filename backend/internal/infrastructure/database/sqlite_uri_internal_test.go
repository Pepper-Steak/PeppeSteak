package database

import "testing"

func TestSQLiteFileURIPathHandlesWindowsDrive(t *testing.T) {
	t.Parallel()

	got := sqliteFileURIPath("C:/Users/Miyu/data ?#.db")
	if got != "/C:/Users/Miyu/data ?#.db" {
		t.Fatalf("SQLite URI path = %q", got)
	}
}
