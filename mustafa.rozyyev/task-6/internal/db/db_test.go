package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/r-mustafa-03/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var (
	errDatabaseUnavailable = errors.New("database unavailable")
	errReadingRows         = errors.New("error reading rows")
)

type mockDatabase struct {
	sqlmock.Sqlmock
}

func newMockDatabase(t *testing.T) (mockDatabase, *db.DBService) {
	t.Helper()

	database, mock, err := sqlmock.New(
		sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, database.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	service := db.New(database)

	return mockDatabase{Sqlmock: mock}, &service
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	t.Run("returns names", func(t *testing.T) {
		t.Parallel()

		mock, service := newMockDatabase(t)
		rows := sqlmock.NewRows([]string{"name"}).AddRow("Ivan").AddRow("Petr")
		mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)

		names, err := service.GetNames()

		require.NoError(t, err)
		require.Equal(t, []string{"Ivan", "Petr"}, names)
	})

	t.Run("returns empty results", func(t *testing.T) {
		t.Parallel()

		mock, service := newMockDatabase(t)
		mock.ExpectQuery("SELECT name FROM users").
			WillReturnRows(sqlmock.NewRows([]string{"name"}))

		names, err := service.GetNames()

		require.NoError(t, err)
		require.Empty(t, names)
	})

	t.Run("returns query error", func(t *testing.T) {
		t.Parallel()

		mock, service := newMockDatabase(t)
		mock.ExpectQuery("SELECT name FROM users").WillReturnError(errDatabaseUnavailable)

		names, err := service.GetNames()

		require.ErrorIs(t, err, errDatabaseUnavailable)
		require.Nil(t, names)
	})

	t.Run("returns scan error", func(t *testing.T) {
		t.Parallel()

		mock, service := newMockDatabase(t)
		rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
		mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)

		names, err := service.GetNames()

		require.ErrorContains(t, err, "rows scanning")
		require.Nil(t, names)
	})

	t.Run("returns row iteration error", func(t *testing.T) {
		t.Parallel()

		mock, service := newMockDatabase(t)
		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Ivan").
			AddRow("Petr").
			RowError(1, errReadingRows)
		mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)

		names, err := service.GetNames()

		require.ErrorIs(t, err, errReadingRows)
		require.ErrorContains(t, err, "rows error")
		require.Nil(t, names)
	})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	t.Run("returns unique names", func(t *testing.T) {
		t.Parallel()

		mock, service := newMockDatabase(t)
		rows := sqlmock.NewRows([]string{"name"}).AddRow("Ivan").AddRow("Petr")
		mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnRows(rows)

		names, err := service.GetUniqueNames()

		require.NoError(t, err)
		require.Equal(t, []string{"Ivan", "Petr"}, names)
	})

	t.Run("returns empty results", func(t *testing.T) {
		t.Parallel()

		mock, service := newMockDatabase(t)
		mock.ExpectQuery("SELECT DISTINCT name FROM users").
			WillReturnRows(sqlmock.NewRows([]string{"name"}))

		names, err := service.GetUniqueNames()

		require.NoError(t, err)
		require.Empty(t, names)
	})

	t.Run("returns query error", func(t *testing.T) {
		t.Parallel()

		mock, service := newMockDatabase(t)
		mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnError(errDatabaseUnavailable)

		names, err := service.GetUniqueNames()

		require.ErrorIs(t, err, errDatabaseUnavailable)
		require.Nil(t, names)
	})

	t.Run("returns scan error", func(t *testing.T) {
		t.Parallel()

		mock, service := newMockDatabase(t)
		rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
		mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnRows(rows)

		names, err := service.GetUniqueNames()

		require.ErrorContains(t, err, "rows scanning")
		require.Nil(t, names)
	})

	t.Run("returns row iteration error", func(t *testing.T) {
		t.Parallel()

		mock, service := newMockDatabase(t)
		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Ivan").
			AddRow("Petr").
			RowError(1, errReadingRows)
		mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnRows(rows)

		names, err := service.GetUniqueNames()

		require.ErrorIs(t, err, errReadingRows)
		require.ErrorContains(t, err, "rows error")
		require.Nil(t, names)
	})
}
