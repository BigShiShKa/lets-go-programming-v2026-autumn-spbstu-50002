package db_test

import (
	"errors"
	"reflect"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"github.com/Ministrius/task-6/internal/db"
)

var (
	errQueryFailed     = errors.New("query failed")
	errIterationFailed = errors.New("iteration failed")
)

type dbTestContext struct {
	service db.DBService
	sqlMock sqlmock.Sqlmock
}

func newDBService(t *testing.T) *dbTestContext {
	t.Helper()

	database, sqlMock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("creating sqlmock database: %v", err)
	}

	t.Cleanup(func() {
		sqlMock.ExpectClose()

		if err := database.Close(); err != nil {
			t.Errorf("closing database: %v", err)
		}

		if err := sqlMock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet SQL expectations: %v", err)
		}
	})

	return &dbTestContext{
		service: db.New(database),
		sqlMock: sqlMock,
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := newDBService(t)

		ctx.sqlMock.ExpectQuery(regexp.QuoteMeta("SELECT name FROM users")).
			WillReturnRows(
				sqlmock.NewRows([]string{"name"}).
					AddRow("Alice").
					AddRow("Bob"),
			)

		names, err := ctx.service.GetNames()
		if err != nil {
			t.Fatalf("GetNames() error = %v", err)
		}

		want := []string{"Alice", "Bob"}
		if !reflect.DeepEqual(names, want) {
			t.Errorf("GetNames() = %v, want %v", names, want)
		}
	})

	t.Run("empty result", func(t *testing.T) {
		t.Parallel()

		ctx := newDBService(t)

		ctx.sqlMock.ExpectQuery(regexp.QuoteMeta("SELECT name FROM users")).
			WillReturnRows(sqlmock.NewRows([]string{"name"}))

		names, err := ctx.service.GetNames()
		if err != nil {
			t.Fatalf("GetNames() error = %v", err)
		}

		if len(names) != 0 {
			t.Errorf("GetNames() = %v, want empty result", names)
		}
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		ctx := newDBService(t)

		ctx.sqlMock.ExpectQuery(regexp.QuoteMeta("SELECT name FROM users")).
			WillReturnError(errQueryFailed)

		names, err := ctx.service.GetNames()
		if !errors.Is(err, errQueryFailed) {
			t.Errorf("GetNames() error = %v, want %v", err, errQueryFailed)
		}

		if names != nil {
			t.Errorf("GetNames() = %v, want nil", names)
		}
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		ctx := newDBService(t)

		ctx.sqlMock.ExpectQuery(regexp.QuoteMeta("SELECT name FROM users")).
			WillReturnRows(
				sqlmock.NewRows([]string{"name", "extra"}).
					AddRow("Alice", "value"),
			)

		names, err := ctx.service.GetNames()
		if err == nil {
			t.Fatal("GetNames() expected scanning error")
		}

		if names != nil {
			t.Errorf("GetNames() = %v, want nil", names)
		}
	})

	t.Run("rows error", func(t *testing.T) {
		t.Parallel()

		ctx := newDBService(t)

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Alice").
			AddRow("Bob").
			RowError(1, errIterationFailed)

		ctx.sqlMock.ExpectQuery(regexp.QuoteMeta("SELECT name FROM users")).
			WillReturnRows(rows)

		names, err := ctx.service.GetNames()
		if !errors.Is(err, errIterationFailed) {
			t.Errorf("GetNames() error = %v, want %v", err, errIterationFailed)
		}

		if names != nil {
			t.Errorf("GetNames() = %v, want nil", names)
		}
	})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := newDBService(t)

		ctx.sqlMock.ExpectQuery(regexp.QuoteMeta("SELECT DISTINCT name FROM users")).
			WillReturnRows(
				sqlmock.NewRows([]string{"name"}).
					AddRow("Alice").
					AddRow("Bob"),
			)

		names, err := ctx.service.GetUniqueNames()
		if err != nil {
			t.Fatalf("GetUniqueNames() error = %v", err)
		}

		want := []string{"Alice", "Bob"}
		if !reflect.DeepEqual(names, want) {
			t.Errorf("GetUniqueNames() = %v, want %v", names, want)
		}
	})

	t.Run("empty result", func(t *testing.T) {
		t.Parallel()

		ctx := newDBService(t)

		ctx.sqlMock.ExpectQuery(regexp.QuoteMeta("SELECT DISTINCT name FROM users")).
			WillReturnRows(sqlmock.NewRows([]string{"name"}))

		names, err := ctx.service.GetUniqueNames()
		if err != nil {
			t.Fatalf("GetUniqueNames() error = %v", err)
		}

		if len(names) != 0 {
			t.Errorf("GetUniqueNames() = %v, want empty result", names)
		}
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		ctx := newDBService(t)

		ctx.sqlMock.ExpectQuery(regexp.QuoteMeta("SELECT DISTINCT name FROM users")).
			WillReturnError(errQueryFailed)

		names, err := ctx.service.GetUniqueNames()
		if !errors.Is(err, errQueryFailed) {
			t.Errorf("GetUniqueNames() error = %v, want %v", err, errQueryFailed)
		}

		if names != nil {
			t.Errorf("GetUniqueNames() = %v, want nil", names)
		}
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		ctx := newDBService(t)

		ctx.sqlMock.ExpectQuery(regexp.QuoteMeta("SELECT DISTINCT name FROM users")).
			WillReturnRows(
				sqlmock.NewRows([]string{"name", "extra"}).
					AddRow("Alice", "value"),
			)

		names, err := ctx.service.GetUniqueNames()
		if err == nil {
			t.Fatal("GetUniqueNames() expected scanning error")
		}

		if names != nil {
			t.Errorf("GetUniqueNames() = %v, want nil", names)
		}
	})

	t.Run("rows error", func(t *testing.T) {
		t.Parallel()

		ctx := newDBService(t)

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Alice").
			AddRow("Bob").
			RowError(1, errIterationFailed)

		ctx.sqlMock.ExpectQuery(regexp.QuoteMeta("SELECT DISTINCT name FROM users")).
			WillReturnRows(rows)

		names, err := ctx.service.GetUniqueNames()
		if !errors.Is(err, errIterationFailed) {
			t.Errorf("GetUniqueNames() error = %v, want %v", err, errIterationFailed)
		}

		if names != nil {
			t.Errorf("GetUniqueNames() = %v, want nil", names)
		}
	})
}
