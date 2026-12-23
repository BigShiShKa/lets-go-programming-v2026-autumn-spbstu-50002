package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Dadnsall/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var (
	errQuery = errors.New("query failed")
	errRow   = errors.New("iteration failed")
)

func TestNamesQueries(t *testing.T) {
	t.Parallel()

	queries := []struct {
		name string
		sql  string
		get  func(db.DBService) ([]string, error)
	}{
		{"names", "SELECT name FROM users", db.DBService.GetNames},
		{"unique names", "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames},
	}

	for _, query := range queries {
		t.Run(query.name, func(t *testing.T) {
			t.Parallel()

			testNamesQuery(t, query.sql, query.get)
		})
	}
}

func testNamesQuery(t *testing.T, query string, get func(db.DBService) ([]string, error)) {
	t.Helper()

	tests := []struct {
		name    string
		rows    func() *sqlmock.Rows
		want    []string
		message string
		cause   error
	}{
		{
			name: "returns names in row order",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).AddRow("Zoe").AddRow("Anna")
			},
			want: []string{"Zoe", "Anna"},
		},
		{
			name: "empty result",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"})
			},
		},
		{
			name:    "query error",
			message: "db query:",
			cause:   errQuery,
		},
		{
			name: "scan error",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow(nil)
			},
			message: "rows scanning:",
		},
		{
			name: "iteration error",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow("Zoe").RowError(1, errRow)
			},
			message: "rows error:",
			cause:   errRow,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)

			t.Cleanup(func() {
				mock.ExpectClose()
				require.NoError(t, conn.Close())
			})

			expected := mock.ExpectQuery(query)
			if tc.rows == nil {
				expected.WillReturnError(tc.cause)
			} else {
				expected.WillReturnRows(tc.rows()).RowsWillBeClosed()
			}

			got, err := get(db.New(conn))
			require.Equal(t, tc.want, got)

			if tc.message == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tc.message)
			}

			if tc.cause != nil {
				require.ErrorIs(t, err, tc.cause)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
