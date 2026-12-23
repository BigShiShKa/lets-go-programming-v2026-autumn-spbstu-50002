package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/shokerchannel2007-stack/task-6/internal/db"
)

var errDatabase = errors.New("database failed")

type dbFixture struct {
	service db.DBService
	mock    sqlmock.Sqlmock
}

func newFixture(t *testing.T) dbFixture {
	t.Helper()

	conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, conn.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return dbFixture{service: db.New(conn), mock: mock}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testNames(t, "SELECT name FROM users", db.DBService.GetNames)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	testNames(t, "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames)
}

func TestGetNamesDuplicates(t *testing.T) {
	t.Parallel()

	fixture := newFixture(t)
	rows := sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow("Anna")
	fixture.mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows).RowsWillBeClosed()

	names, err := fixture.service.GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{"Anna", "Anna"}, names)
}

func testNames(t *testing.T, query string, getNames func(db.DBService) ([]string, error)) {
	t.Helper()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		fixture := newFixture(t)
		rows := sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow("Pavel")
		fixture.mock.ExpectQuery(query).WillReturnRows(rows).RowsWillBeClosed()

		names, err := getNames(fixture.service)
		require.NoError(t, err)
		require.Equal(t, []string{"Anna", "Pavel"}, names)
	})

	t.Run("empty", func(t *testing.T) {
		t.Parallel()

		fixture := newFixture(t)
		rows := sqlmock.NewRows([]string{"name"})
		fixture.mock.ExpectQuery(query).WillReturnRows(rows).RowsWillBeClosed()

		names, err := getNames(fixture.service)
		require.NoError(t, err)
		require.Empty(t, names)
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		fixture := newFixture(t)
		fixture.mock.ExpectQuery(query).WillReturnError(errDatabase)

		names, err := getNames(fixture.service)
		require.ErrorIs(t, err, errDatabase)
		require.ErrorContains(t, err, "db query:")
		require.Nil(t, names)
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		fixture := newFixture(t)
		rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
		fixture.mock.ExpectQuery(query).WillReturnRows(rows).RowsWillBeClosed()

		names, err := getNames(fixture.service)
		require.ErrorContains(t, err, "rows scanning:")
		require.Nil(t, names)
	})

	t.Run("row error", func(t *testing.T) {
		t.Parallel()

		fixture := newFixture(t)
		rows := sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow("Pavel").RowError(1, errDatabase)
		fixture.mock.ExpectQuery(query).WillReturnRows(rows).RowsWillBeClosed()

		names, err := getNames(fixture.service)
		require.ErrorIs(t, err, errDatabase)
		require.ErrorContains(t, err, "rows error:")
		require.Nil(t, names)
	})
}
