package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hirachi5821/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var errDatabase = errors.New("database failure")

func TestNew(t *testing.T) {
	t.Parallel()

	conn, _, err := sqlmock.New()
	require.NoError(t, err)

	defer conn.Close()

	require.Same(t, conn, db.New(conn).DB)
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testNames(t, "SELECT name FROM users", db.DBService.GetNames, true)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	testNames(t, "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames, false)
}

func testNames(
	t *testing.T,
	query string,
	call func(db.DBService) ([]string, error),
	duplicates bool,
) {
	t.Helper()

	type testCase struct {
		name     string
		rows     func() *sqlmock.Rows
		queryErr error
		want     []string
		errText  string
		cause    error
	}

	cases := []testCase{
		{
			name: "success",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).
					AddRow("Ivan").
					AddRow("Anna")
			},
			want: []string{"Ivan", "Anna"},
		},
		{
			name: "empty",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"})
			},
		},
		{
			name:     "query_error",
			queryErr: errDatabase,
			errText:  "db query: ",
			cause:    errDatabase,
		},
		{
			name: "scan_error",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).
					AddRow("Ivan").
					AddRow(nil)
			},
			errText: "rows scanning: ",
		},
		{
			name: "row_error",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).
					AddRow("Ivan").
					AddRow("Anna").
					RowError(1, errDatabase)
			},
			errText: "rows error: ",
			cause:   errDatabase,
		},
	}

	if duplicates {
		cases = append(cases, testCase{
			name: "duplicates",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).
					AddRow("Ivan").
					AddRow("Ivan")
			},
			want: []string{"Ivan", "Ivan"},
		})
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			conn, mock, err := sqlmock.New(
				sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
			)
			require.NoError(t, err)

			defer conn.Close()

			expectation := mock.ExpectQuery(query).WithoutArgs()

			if tc.queryErr != nil {
				expectation.WillReturnError(tc.queryErr)
			} else {
				expectation.WillReturnRows(tc.rows()).RowsWillBeClosed()
			}

			got, err := call(db.New(conn))
			if tc.errText != "" {
				require.ErrorContains(t, err, tc.errText)

				if tc.cause != nil {
					require.ErrorIs(t, err, tc.cause)
				}

				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.want, got)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
