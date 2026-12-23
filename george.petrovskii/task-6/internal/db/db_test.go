package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/Qw1sstzzz/task-6/internal/db"
)

var (
	errQuery = errors.New("query failed")
	errRows  = errors.New("rows failed")
)

type dbTestCase struct {
	name     string
	rows     *sqlmock.Rows
	queryErr error
	want     []string
	wantErr  error
	errText  string
}

func dbTestCases() []dbTestCase {
	newRows := func() *sqlmock.Rows {
		return sqlmock.NewRows([]string{"name"})
	}

	return []dbTestCase{
		{
			name: "success",
			rows: newRows().AddRow("George").AddRow("Polina"),
			want: []string{"George", "Polina"},
		},
		{
			name: "single row",
			rows: newRows().AddRow("George"),
			want: []string{"George"},
		},
		{
			name: "duplicate names",
			rows: newRows().AddRow("Polina").AddRow("Polina"),
			want: []string{"Polina", "Polina"},
		},
		{
			name: "empty result",
			rows: newRows(),
		},
		{
			name:     "query error",
			queryErr: errQuery,
			wantErr:  errQuery,
			errText:  "db query",
		},
		{
			name:    "scan error on second row",
			rows:    newRows().AddRow("George").AddRow(nil),
			errText: "rows scanning",
		},
		{
			name:    "rows error on second row",
			rows:    newRows().AddRow("George").AddRow("Polina").RowError(1, errRows),
			wantErr: errRows,
			errText: "rows error",
		},
		{
			name:    "scan error",
			rows:    newRows().AddRow(nil),
			errText: "rows scanning",
		},
		{
			name:    "rows error",
			rows:    newRows().AddRow("George").RowError(0, errRows),
			wantErr: errRows,
			errText: "rows error",
		},
	}
}

func runDBTests(t *testing.T, query string, method func(db.DBService) ([]string, error)) {
	t.Helper()

	for _, tc := range dbTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)

			defer conn.Close()

			expected := mock.ExpectQuery(query)
			if tc.queryErr != nil {
				expected.WillReturnError(tc.queryErr)
			} else {
				expected.WillReturnRows(tc.rows).RowsWillBeClosed()
			}

			got, err := method(db.New(conn))

			if tc.errText != "" {
				require.ErrorContains(t, err, tc.errText)
			} else {
				require.NoError(t, err)
			}

			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
			}

			require.Equal(t, tc.want, got)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	runDBTests(t, "SELECT name FROM users", db.DBService.GetNames)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	runDBTests(t, "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames)
}
