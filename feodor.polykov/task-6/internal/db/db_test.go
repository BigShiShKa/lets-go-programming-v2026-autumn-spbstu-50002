package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/feodorpol2006-crypto/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var (
	errQuery = errors.New("query failed")
	errRows  = errors.New("rows failed")
)

func TestGetNames(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		database, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
		require.NoError(t, err)
		defer database.Close()

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Anna").
			AddRow("Boris")

		mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)

		names, err := db.New(database).GetNames()

		require.NoError(t, err)
		require.Equal(t, []string{"Anna", "Boris"}, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		database, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
		require.NoError(t, err)
		defer database.Close()

		expected := errQuery

		mock.ExpectQuery("SELECT name FROM users").WillReturnError(expected)

		names, err := db.New(database).GetNames()

		require.ErrorIs(t, err, expected)
		require.Nil(t, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		database, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
		require.NoError(t, err)
		defer database.Close()

		rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
		mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)

		names, err := db.New(database).GetNames()

		require.ErrorContains(t, err, "rows scanning")
		require.Nil(t, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("rows error", func(t *testing.T) {
		t.Parallel()

		database, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
		require.NoError(t, err)
		defer database.Close()

		expected := errRows

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Anna").
			AddRow("Boris").
			RowError(1, expected)

		mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)

		names, err := db.New(database).GetNames()

		require.ErrorIs(t, err, expected)
		require.ErrorContains(t, err, "rows error")
		require.Nil(t, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		database, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
		require.NoError(t, err)
		defer database.Close()

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Anna").
			AddRow("Boris").
			AddRow("Vera")

		mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnRows(rows)

		names, err := db.New(database).GetUniqueNames()

		require.NoError(t, err)
		require.Equal(t, []string{"Anna", "Boris", "Vera"}, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		database, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
		require.NoError(t, err)
		defer database.Close()

		expected := errQuery

		mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnError(expected)

		names, err := db.New(database).GetUniqueNames()

		require.ErrorIs(t, err, expected)
		require.Nil(t, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		database, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
		require.NoError(t, err)
		defer database.Close()

		rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
		mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnRows(rows)

		names, err := db.New(database).GetUniqueNames()

		require.ErrorContains(t, err, "rows scanning")
		require.Nil(t, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("rows error", func(t *testing.T) {
		t.Parallel()

		database, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
		require.NoError(t, err)
		defer database.Close()

		expected := errRows

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Anna").
			AddRow("Boris").
			RowError(1, expected)

		mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnRows(rows)

		names, err := db.New(database).GetUniqueNames()

		require.ErrorIs(t, err, expected)
		require.ErrorContains(t, err, "rows error")
		require.Nil(t, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}
