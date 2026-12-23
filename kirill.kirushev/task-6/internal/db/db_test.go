package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/qwwwf/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var (
	errDatabaseUnavailable = errors.New("database unavailable")
	errReadingRows         = errors.New("error reading rows")
)

func TestGetNamesSuccess(t *testing.T) {
	t.Parallel()

	database, mock, err := sqlmock.New(
		sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
	)
	require.NoError(t, err)
	defer database.Close()

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow("Ivan").
		AddRow("Petr")

	mock.ExpectQuery("SELECT name FROM users").
		WillReturnRows(rows)

	service := db.New(database)

	names, err := service.GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{"Ivan", "Petr"}, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetNamesQueryError(t *testing.T) {
	t.Parallel()

	database, mock, err := sqlmock.New(
		sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
	)
	require.NoError(t, err)
	defer database.Close()

	expectedErr := errDatabaseUnavailable

	mock.ExpectQuery("SELECT name FROM users").
		WillReturnError(expectedErr)

	service := db.New(database)

	names, err := service.GetNames()

	require.ErrorIs(t, err, expectedErr)
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetNamesScanError(t *testing.T) {
	t.Parallel()

	database, mock, err := sqlmock.New(
		sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
	)
	require.NoError(t, err)
	defer database.Close()

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow(nil)

	mock.ExpectQuery("SELECT name FROM users").
		WillReturnRows(rows)

	service := db.New(database)

	names, err := service.GetNames()

	require.ErrorContains(t, err, "rows scanning")
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetNamesRowsError(t *testing.T) {
	t.Parallel()

	database, mock, err := sqlmock.New(
		sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
	)
	require.NoError(t, err)
	defer database.Close()

	expectedErr := errReadingRows

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow("Ivan").
		AddRow("Petr").
		RowError(1, expectedErr)

	mock.ExpectQuery("SELECT name FROM users").
		WillReturnRows(rows)

	service := db.New(database)

	names, err := service.GetNames()

	require.ErrorIs(t, err, expectedErr)
	require.ErrorContains(t, err, "rows error")
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUniqueNamesSuccess(t *testing.T) {
	t.Parallel()

	database, mock, err := sqlmock.New(
		sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
	)
	require.NoError(t, err)
	defer database.Close()

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow("Ivan").
		AddRow("Petr").
		AddRow("Anna")

	mock.ExpectQuery("SELECT DISTINCT name FROM users").
		WillReturnRows(rows)

	service := db.New(database)

	names, err := service.GetUniqueNames()

	require.NoError(t, err)
	require.Equal(t, []string{"Ivan", "Petr", "Anna"}, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUniqueNamesQueryError(t *testing.T) {
	t.Parallel()

	database, mock, err := sqlmock.New(
		sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
	)
	require.NoError(t, err)
	defer database.Close()

	expectedErr := errDatabaseUnavailable

	mock.ExpectQuery("SELECT DISTINCT name FROM users").
		WillReturnError(expectedErr)

	service := db.New(database)

	names, err := service.GetUniqueNames()

	require.ErrorIs(t, err, expectedErr)
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUniqueNamesScanError(t *testing.T) {
	t.Parallel()

	database, mock, err := sqlmock.New(
		sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
	)
	require.NoError(t, err)
	defer database.Close()

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow(nil)

	mock.ExpectQuery("SELECT DISTINCT name FROM users").
		WillReturnRows(rows)

	service := db.New(database)

	names, err := service.GetUniqueNames()

	require.ErrorContains(t, err, "rows scanning")
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUniqueNamesRowsError(t *testing.T) {
	t.Parallel()

	database, mock, err := sqlmock.New(
		sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
	)
	require.NoError(t, err)
	defer database.Close()

	expectedErr := errReadingRows

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow("Ivan").
		AddRow("Petr").
		RowError(1, expectedErr)

	mock.ExpectQuery("SELECT DISTINCT name FROM users").
		WillReturnRows(rows)

	service := db.New(database)

	names, err := service.GetUniqueNames()

	require.ErrorIs(t, err, expectedErr)
	require.ErrorContains(t, err, "rows error")
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}
