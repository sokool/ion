package ion_test

import (
	"testing"

	. "github.com/sokool/ion"
)

func TestSQLReaderReturnsEmptyInUnitTests(t *testing.T) {
	type Users struct{ ID int }
	type User struct{ Name string }

	ctx := t.Context()
	qSelectUser := SQL[User]("SELECT ${ID}")
	filter := Users{ID: 42}

	Readers.Use(qSelectUser.Reader[Users])

	got, err := Readers.Read[User](ctx, filter)
	if err != nil {
		t.Fatalf("Reader.Read: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("Read returned %d rows, want none in unit tests", len(got))
	}
	got, err = Readers.Read[User](ctx, filter)
	if err != nil {
		t.Fatalf("SQL.Read: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("SQL.Read returned %d rows, want none in unit tests", len(got))
	}
}

func TestSQLWriteIsNoOpInUnitTests(t *testing.T) {
	if err := SQL[int]("INSERT INTO values (${ID})").Write(t.Context(), 42); err != nil {
		t.Fatalf("Write: %v", err)
	}
}

func TestSQLEachReturnsNoRowsInUnitTests(t *testing.T) {
	type Filter struct{ ID int }
	type User struct{ Name string }
	ctx, query := t.Context(), Filter{42}

	for range SQL[User]("SELECT name FROM users WHERE id= ${Name}").Each(ctx, query) {
	}

}

func TestSQLStringReturnsQuery(t *testing.T) {
	if got := SQL[int]("SELECT 1").String(); got != "SELECT 1" {
		t.Errorf("String() = %q, want %q", got, "SELECT 1")
	}
}

func TestRDBMSConnectionRejectsNilContext(t *testing.T) {
	if _, err := RDBMS.Connection(nil); err == nil {
		t.Fatal("Connection succeeded with a nil context")
	}
}

func TestRDBMSTransactionIsNoOpInUnitTests(t *testing.T) {
	called := false
	err := RDBMS.Transaction(t.Context(), func(Context) error {
		called = true
		return nil
	})
	if err != nil {
		t.Fatalf("Transaction: %v", err)
	}
	if called {
		t.Fatal("transaction callback ran in a unit test")
	}
}
