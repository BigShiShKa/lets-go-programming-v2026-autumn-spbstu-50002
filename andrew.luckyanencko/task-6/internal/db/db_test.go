package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Ziptor/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var errDatabase = errors.New("database unavailable")

func TestNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		query string
		read  func(db.DBService) ([]string, error)
		want  []string
	}{
		{"all", "SELECT name FROM users", db.DBService.GetNames, []string{"Anna", "Ivan", "Anna"}},
		{"unique", "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames, []string{"Anna", "Ivan"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)
			defer conn.Close()

			service := db.New(conn)
			rows := sqlmock.NewRows([]string{"name"})

			for _, name := range test.want {
				rows.AddRow(name)
			}

			mock.ExpectQuery(test.query).WillReturnRows(rows).RowsWillBeClosed()
			names, err := test.read(service)
			require.NoError(t, err)
			require.Equal(t, test.want, names)

			mock.ExpectQuery(test.query).WillReturnRows(sqlmock.NewRows([]string{"name"}))
			names, err = test.read(service)
			require.NoError(t, err)
			require.Empty(t, names)

			mock.ExpectQuery(test.query).WillReturnError(errDatabase)
			_, err = test.read(service)
			require.ErrorIs(t, err, errDatabase)
			require.ErrorContains(t, err, "db query")

			invalid := sqlmock.NewRows([]string{"name"}).AddRow(nil)
			mock.ExpectQuery(test.query).WillReturnRows(invalid).RowsWillBeClosed()
			_, err = test.read(service)
			require.ErrorContains(t, err, "rows scanning")

			broken := sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow("Ivan").RowError(1, errDatabase)
			mock.ExpectQuery(test.query).WillReturnRows(broken)
			_, err = test.read(service)
			require.ErrorIs(t, err, errDatabase)
			require.ErrorContains(t, err, "rows error")
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
