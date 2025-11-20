package build

import (
	"net/url"
	"testing"
)

func TestDSNBuilders(t *testing.T) {
	t.Run("MySQL DSN", func(t *testing.T) {
		dsn := BuildMySQLDSN("root", "secret", "127.0.0.1", 3306, "testdatabase")

		expected := "root:secret@tcp(127.0.0.1:3306)/testdatabase?parseTime=True"
		if dsn != expected {
			t.Fatalf("expected %q, got %q", expected, dsn)
		}
	})

	t.Run("Postgres DSN", func(t *testing.T) {
		dsn := BuildPostgresDSN("test_user", "secret", "localhost", 5432, "mydb")

		parsed, err := url.Parse(dsn)
		if err != nil {
			t.Fatalf("failed to parse dsn: %v", err)
		}

		if parsed.Scheme != "postgres" {
			t.Fatalf("expected scheme 'postgres', got %q", parsed.Scheme)
		}

		if parsed.User.Username() != "test_user" {
			t.Fatalf("expected user 'test_user', got %q", parsed.User.Username())
		}

		pass, _ := parsed.User.Password()
		if pass != "secret" {
			t.Fatalf("expected password 'secret', got %q", pass)
		}

		if parsed.Host != "localhost:5432" {
			t.Fatalf("expected host 'localhost:5432', got %q", parsed.Host)
		}

		if parsed.Path != "/mydb" {
			t.Fatalf("expected path '/mydb', got %q", parsed.Path)
		}

		if parsed.Query().Get("sslmode") != "disable" {
			t.Fatalf("expected sslmode=disable")
		}
	})
}
