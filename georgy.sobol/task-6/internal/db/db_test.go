package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/g-sobolevich/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var (
	errTestQuery = errors.New("query failed")
	errTestRows  = errors.New("rows iteration failed")
)

type testDB struct {
	mock    sqlmock.Sqlmock
	service db.DBService
}

func newTestDB(t *testing.T) testDB {
	t.Helper()

	serv, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err, "create sqlmock")

	t.Cleanup(func() {
		_ = serv.Close()
	})
	t.Cleanup(func() {
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return testDB{
		mock:    mock,
		service: db.New(serv),
	}
}

func (tdb *testDB) verify(t *testing.T, got []string, err error, tc testCase) {
	t.Helper()

	require.NoError(t, tdb.mock.ExpectationsWereMet(), "unmet sqlmock expectations")

	if tc.wantErr {
		require.Error(t, err)

		if tc.errIs != nil {
			require.ErrorIs(t, err, tc.errIs)
		}

		if tc.errContains != "" {
			require.ErrorContains(t, err, tc.errContains)
		}

		return
	}

	require.NoError(t, err)
	require.Equal(t, tc.want, got)
}

type testCase struct {
	name        string
	setup       func(mock sqlmock.Sqlmock)
	want        []string
	wantErr     bool
	errIs       error
	errContains string
}

func runNamesTest(t *testing.T, tests []testCase, call func(db.DBService) ([]string, error)) {
	t.Helper()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tdb := newTestDB(t)
			tt.setup(tdb.mock)

			got, err := call(tdb.service)

			tdb.verify(t, got, err, tt)
		})
	}
}

func TestNew(t *testing.T) {
	t.Parallel()

	mockDB, _, err := sqlmock.New()
	require.NoError(t, err)

	defer mockDB.Close()

	service := db.New(mockDB)
	require.Equal(t, mockDB, service.DB)
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	const query = "SELECT name FROM users"

	tests := []testCase{
		{
			name: "returns all rows",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnRows(
					sqlmock.NewRows([]string{"name"}).
						AddRow("Alice").
						AddRow("Daniel").
						AddRow("Vlad"),
				)
			},
			want: []string{"Alice", "Daniel", "Vlad"},
		},
		{
			name: "returns nil when there are no rows",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnRows(
					sqlmock.NewRows([]string{"name"}),
				)
			},
			want: nil,
		},
		{
			name: "query error",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnError(errTestQuery)
			},
			wantErr: true,
			errIs:   errTestQuery,
		},
		{
			name: "scan error",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnRows(
					sqlmock.NewRows([]string{"name"}).
						AddRow(nil),
				)
			},
			wantErr:     true,
			errContains: "rows scanning",
		},
		{
			name: "rows error",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnRows(
					sqlmock.NewRows([]string{"name"}).
						AddRow("Nino").
						RowError(0, errTestRows),
				)
			},
			wantErr: true,
			errIs:   errTestRows,
		},
	}

	runNamesTest(t, tests, func(s db.DBService) ([]string, error) {
		return s.GetNames()
	})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	const query = "SELECT DISTINCT name FROM users"

	tests := []testCase{
		{
			name: "returns unique rows",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnRows(
					sqlmock.NewRows([]string{"name"}).
						AddRow("Alice").
						AddRow("Daniel"),
				)
			},
			want: []string{"Alice", "Daniel"},
		},
		{
			name: "returns nil when there are no rows",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnRows(
					sqlmock.NewRows([]string{"name"}),
				)
			},
			want: nil,
		},
		{
			name: "query error",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnError(errTestQuery)
			},
			wantErr: true,
			errIs:   errTestQuery,
		},
		{
			name: "scan error",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnRows(
					sqlmock.NewRows([]string{"name"}).
						AddRow(nil),
				)
			},
			wantErr:     true,
			errContains: "rows scanning",
		},
		{
			name: "rows error",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnRows(
					sqlmock.NewRows([]string{"name"}).
						AddRow("Nino").
						RowError(0, errTestRows),
				)
			},
			wantErr: true,
			errIs:   errTestRows,
		},
	}

	runNamesTest(t, tests, func(s db.DBService) ([]string, error) {
		return s.GetUniqueNames()
	})
}
