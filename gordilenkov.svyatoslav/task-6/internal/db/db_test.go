package db_test

import (
	"database/sql"
	"io"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/BigShiShKa/task-6/internal/db"
)

func TestDBServiceQueries(t *testing.T) {
	t.Parallel()

	methods := []struct {
		name  string
		query string
		call  func(db.DBService) ([]string, error)
	}{
		{
			name:  "GetNames",
			query: "SELECT name FROM users",
			call:  db.DBService.GetNames,
		},
		{
			name:  "GetUniqueNames",
			query: "SELECT DISTINCT name FROM users",
			call:  db.DBService.GetUniqueNames,
		},
	}

	for _, method := range methods {
		t.Run(method.name, func(t *testing.T) {
			t.Parallel()

			queryErr := sql.ErrConnDone
			rowsErr := io.ErrUnexpectedEOF
			tests := []struct {
				name       string
				rows       *sqlmock.Rows
				queryErr   error
				want       []string
				wantErr    error
				errContext string
			}{
				{
					name: "names in database order",
					rows: sqlmock.NewRows([]string{"name"}).AddRow("Bob").AddRow("Alice"),
					want: []string{"Bob", "Alice"},
				},
				{
					name: "empty result",
					rows: sqlmock.NewRows([]string{"name"}),
				},
				{
					name:       "query error",
					queryErr:   queryErr,
					wantErr:    queryErr,
					errContext: "db query:",
				},
				{
					name:       "scan error after valid row",
					rows:       sqlmock.NewRows([]string{"name"}).AddRow("Alice").AddRow(nil),
					errContext: "rows scanning:",
				},
				{
					name:       "row error after valid row",
					rows:       sqlmock.NewRows([]string{"name"}).AddRow("Alice").AddRow("Bob").RowError(1, rowsErr),
					wantErr:    rowsErr,
					errContext: "rows error:",
				},
			}

			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					t.Parallel()

					sqlDB, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
					require.NoError(t, err)

					t.Cleanup(func() {
						require.NoError(t, sqlDB.Close())
						require.NoError(t, mock.ExpectationsWereMet())
					})

					expectation := mock.ExpectQuery(method.query).WithArgs()
					if tt.queryErr != nil {
						expectation.WillReturnError(tt.queryErr)
					} else {
						expectation.WillReturnRows(tt.rows).RowsWillBeClosed()
					}

					mock.ExpectClose()

					names, err := method.call(db.New(sqlDB))
					if tt.errContext != "" {
						require.ErrorContains(t, err, tt.errContext)
						require.Nil(t, names)

						if tt.wantErr != nil {
							require.ErrorIs(t, err, tt.wantErr)
						}

						return
					}

					require.NoError(t, err)
					require.Equal(t, tt.want, names)
				})
			}
		})
	}
}
