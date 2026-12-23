package db_test

import (
	"errors"
	"testing"

	"github.com/Waffletsa1/task-6/internal/db"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

var (
	errQueryFailed = errors.New("query failed")
	errRowsFailed  = errors.New("rows failed")
)

func TestDBService_GetNames(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)
		t.Cleanup(func() { mockDB.Close() })

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Ivan").
			AddRow("Gena")

		mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)

		service := db.New(mockDB)
		names, err := service.GetNames()

		require.NoError(t, err)
		require.Equal(t, []string{"Ivan", "Gena"}, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)
		t.Cleanup(func() { mockDB.Close() })

		mock.ExpectQuery("SELECT name FROM users").WillReturnError(errQueryFailed)

		service := db.New(mockDB)
		names, err := service.GetNames()

		require.ErrorIs(t, err, errQueryFailed)
		require.Nil(t, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)
		t.Cleanup(func() { mockDB.Close() })

		rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
		mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)

		service := db.New(mockDB)
		names, err := service.GetNames()

		require.Error(t, err)
		require.Nil(t, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("rows error", func(t *testing.T) {
		t.Parallel()

		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)
		t.Cleanup(func() { mockDB.Close() })

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Ivan").
			RowError(0, errRowsFailed)
		mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)

		service := db.New(mockDB)
		names, err := service.GetNames()

		require.ErrorIs(t, err, errRowsFailed)
		require.Nil(t, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestDBService_GetUniqueNames(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)
		t.Cleanup(func() { mockDB.Close() })

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Ivan").
			AddRow("Gena")

		mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnRows(rows)

		service := db.New(mockDB)
		names, err := service.GetUniqueNames()

		require.NoError(t, err)
		require.Equal(t, []string{"Ivan", "Gena"}, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)
		t.Cleanup(func() { mockDB.Close() })

		mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnError(errQueryFailed)

		service := db.New(mockDB)
		names, err := service.GetUniqueNames()

		require.ErrorIs(t, err, errQueryFailed)
		require.Nil(t, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)
		t.Cleanup(func() { mockDB.Close() })

		rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
		mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnRows(rows)

		service := db.New(mockDB)
		names, err := service.GetUniqueNames()

		require.Error(t, err)
		require.Nil(t, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("rows error", func(t *testing.T) {
		t.Parallel()

		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)
		t.Cleanup(func() { mockDB.Close() })

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Ivan").
			RowError(0, errRowsFailed)
		mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnRows(rows)

		service := db.New(mockDB)
		names, err := service.GetUniqueNames()

		require.ErrorIs(t, err, errRowsFailed)
		require.Nil(t, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}
