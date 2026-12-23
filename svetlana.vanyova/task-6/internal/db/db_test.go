package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/KarKar07/task-6/internal/db"
)

const (
	namesQuery       = "SELECT name FROM users"
	uniqueNamesQuery = "SELECT DISTINCT name FROM users"
)

var (
	errQuery = errors.New("query failed")
	errRead  = errors.New("read failed")
)

type testDB struct {
	service db.DBService
	mock    sqlmock.Sqlmock
}

func setupDB(t *testing.T) testDB {
	t.Helper()

	conn, mock, err := sqlmock.New(
		sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = conn.Close()
	})
	t.Cleanup(func() {
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return testDB{service: db.New(conn), mock: mock}
}

func TestNew(t *testing.T) {
	t.Parallel()

	conn, _, err := sqlmock.New()
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = conn.Close()
	})

	require.Same(t, conn, db.New(conn).DB)
}

func TestGetNamesSuccess(t *testing.T) {
	t.Parallel()

	env := setupDB(t)

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow("Mila").
		AddRow("Denis").
		AddRow("Mila")

	env.mock.ExpectQuery(namesQuery).
		WillReturnRows(rows).
		RowsWillBeClosed()

	names, err := env.service.GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{"Mila", "Denis", "Mila"}, names)
}

func TestGetNamesEmpty(t *testing.T) {
	t.Parallel()

	env := setupDB(t)

	env.mock.ExpectQuery(namesQuery).
		WillReturnRows(sqlmock.NewRows([]string{"name"})).
		RowsWillBeClosed()

	names, err := env.service.GetNames()

	require.NoError(t, err)
	require.Nil(t, names)
}

func TestGetNamesQueryError(t *testing.T) {
	t.Parallel()

	env := setupDB(t)

	env.mock.ExpectQuery(namesQuery).
		WillReturnError(errQuery)

	names, err := env.service.GetNames()

	require.ErrorIs(t, err, errQuery)
	require.ErrorContains(t, err, "db query:")
	require.Nil(t, names)
}

func TestGetNamesScanError(t *testing.T) {
	t.Parallel()

	env := setupDB(t)

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow(nil)

	env.mock.ExpectQuery(namesQuery).
		WillReturnRows(rows).
		RowsWillBeClosed()

	names, err := env.service.GetNames()

	require.ErrorContains(t, err, "rows scanning:")
	require.Nil(t, names)
}

func TestGetNamesRowsError(t *testing.T) {
	t.Parallel()

	env := setupDB(t)

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow("Mila").
		RowError(0, errRead)

	env.mock.ExpectQuery(namesQuery).
		WillReturnRows(rows).
		RowsWillBeClosed()

	names, err := env.service.GetNames()

	require.ErrorIs(t, err, errRead)
	require.ErrorContains(t, err, "rows error:")
	require.Nil(t, names)
}

func TestGetUniqueNamesSuccess(t *testing.T) {
	t.Parallel()

	env := setupDB(t)

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow("Mila").
		AddRow("Denis")

	env.mock.ExpectQuery(uniqueNamesQuery).
		WillReturnRows(rows).
		RowsWillBeClosed()

	names, err := env.service.GetUniqueNames()

	require.NoError(t, err)
	require.Equal(t, []string{"Mila", "Denis"}, names)
}

func TestGetUniqueNamesEmpty(t *testing.T) {
	t.Parallel()

	env := setupDB(t)

	env.mock.ExpectQuery(uniqueNamesQuery).
		WillReturnRows(sqlmock.NewRows([]string{"name"})).
		RowsWillBeClosed()

	names, err := env.service.GetUniqueNames()

	require.NoError(t, err)
	require.Nil(t, names)
}

func TestGetUniqueNamesQueryError(t *testing.T) {
	t.Parallel()

	env := setupDB(t)

	env.mock.ExpectQuery(uniqueNamesQuery).
		WillReturnError(errQuery)

	names, err := env.service.GetUniqueNames()

	require.ErrorIs(t, err, errQuery)
	require.ErrorContains(t, err, "db query:")
	require.Nil(t, names)
}

func TestGetUniqueNamesScanError(t *testing.T) {
	t.Parallel()

	env := setupDB(t)

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow(nil)

	env.mock.ExpectQuery(uniqueNamesQuery).
		WillReturnRows(rows).
		RowsWillBeClosed()

	names, err := env.service.GetUniqueNames()

	require.ErrorContains(t, err, "rows scanning:")
	require.Nil(t, names)
}

func TestGetUniqueNamesRowsError(t *testing.T) {
	t.Parallel()

	env := setupDB(t)

	rows := sqlmock.NewRows([]string{"name"}).
		AddRow("Mila").
		RowError(0, errRead)

	env.mock.ExpectQuery(uniqueNamesQuery).
		WillReturnRows(rows).
		RowsWillBeClosed()

	names, err := env.service.GetUniqueNames()

	require.ErrorIs(t, err, errRead)
	require.ErrorContains(t, err, "rows error:")
	require.Nil(t, names)
}
