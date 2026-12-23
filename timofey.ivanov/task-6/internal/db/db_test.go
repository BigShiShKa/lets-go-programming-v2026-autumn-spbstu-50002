package db_test

import (
	"errors"
	"task-6/internal/db"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var errExpected = errors.New("expected error")

func TestDBService(t *testing.T) {
	t.Parallel()

	methods := []struct {
		name  string
		query string
		call  func(db.DBService) ([]string, error)
	}{
		{"GetNames", "SELECT name FROM users", db.DBService.GetNames},
		{"GetUniqueNames", "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames},
	}

	cases := []struct {
		name     string
		rows     func() *sqlmock.Rows
		queryErr error
		want     []string
		errText  string
	}{
		{
			name: "success",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).AddRow("Alice").AddRow("Bob")
			},
			want: []string{"Alice", "Bob"},
		},
		{
			name: "empty result",
			rows: func() *sqlmock.Rows { return sqlmock.NewRows([]string{"name"}) },
		},
		{
			name:     "query error",
			queryErr: errExpected,
			errText:  "db query",
		},
		{
			name: "scan error",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).AddRow(nil)
			},
			errText: "rows scanning",
		},
		{
			name: "rows error",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).AddRow("Alice").RowError(0, errExpected)
			},
			errText: "rows error",
		},
	}

	for _, method := range methods {
		for _, tc := range cases {
			t.Run(method.name+"/"+tc.name, func(t *testing.T) {
				t.Parallel()

				conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
				require.NoError(t, err)

				defer conn.Close()

				expect := mock.ExpectQuery(method.query)
				if tc.queryErr != nil {
					expect.WillReturnError(tc.queryErr)
				} else {
					expect.WillReturnRows(tc.rows())
				}

				got, err := method.call(db.New(conn))

				if tc.errText != "" {
					require.ErrorContains(t, err, tc.errText)
					assert.Nil(t, got)
				} else {
					require.NoError(t, err)
					assert.Equal(t, tc.want, got)
				}

				assert.NoError(t, mock.ExpectationsWereMet())
			})
		}
	}
}
