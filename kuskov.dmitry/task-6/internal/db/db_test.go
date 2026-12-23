package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hjnhjnhjncf/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var errDatabase = errors.New("database unavailable")

func TestNames(t *testing.T) {
	t.Parallel()

	for _, method := range []struct {
		name, query string
		call        func(db.DBService) ([]string, error)
		want        []string
	}{
		{"all", "SELECT name FROM users", db.DBService.GetNames, []string{"Anna", "Ivan", "Anna"}},
		{"unique", "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames, []string{"Anna", "Ivan"}},
	} {
		t.Run(method.name, func(t *testing.T) {
			t.Parallel()

			const queryError = "query error"

			for _, scenario := range []string{"success", "empty", queryError, "scan error", "row error"} {
				t.Run(scenario, func(t *testing.T) {
					t.Parallel()

					conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
					require.NoError(t, err)
					defer conn.Close()

					query := mock.ExpectQuery(method.query).WithoutArgs()
					rows := sqlmock.NewRows([]string{"name"})

					var want []string

					switch scenario {
					case "success":
						want = method.want
						for _, name := range want {
							rows.AddRow(name)
						}
					case queryError:
						query.WillReturnError(errDatabase)
					case "scan error":
						rows.AddRow(nil)
					case "row error":
						rows.AddRow("Anna").AddRow("Ivan").RowError(1, errDatabase)
					}

					if scenario != queryError {
						query.WillReturnRows(rows).RowsWillBeClosed()
					}

					got, err := method.call(db.New(conn))

					switch scenario {
					case queryError, "row error":
						require.ErrorIs(t, err, errDatabase)
					case "scan error":
						require.ErrorContains(t, err, "rows scanning")
					default:
						require.NoError(t, err)
					}

					require.Equal(t, want, got)
					require.NoError(t, mock.ExpectationsWereMet())
				})
			}
		})
	}
}
