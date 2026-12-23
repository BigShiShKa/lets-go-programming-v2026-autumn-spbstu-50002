package db_test

import (
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/Dobriash113/task-6/internal/db"
)

const (
	queryNames       = "SELECT name FROM users"
	queryUniqueNames = "SELECT DISTINCT name FROM users"
)

var errExpected = errors.New("expected error")

type testCase struct {
	name      string
	rows      *sqlmock.Rows
	queryErr  error
	expected  []string
	wantErr   bool
	wantErrIs error
}

func newRows(values ...any) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})

	for _, value := range values {
		rows = rows.AddRow(value)
	}

	return rows
}

func testCases() []testCase {
	return []testCase{
		{
			name:      "success",
			rows:      newRows("Ivan", "Gena228"),
			queryErr:  nil,
			expected:  []string{"Ivan", "Gena228"},
			wantErr:   false,
			wantErrIs: nil,
		},
		{
			name:      "empty result",
			rows:      newRows(),
			queryErr:  nil,
			expected:  nil,
			wantErr:   false,
			wantErrIs: nil,
		},
		{
			name:      "query error",
			rows:      nil,
			queryErr:  errExpected,
			expected:  nil,
			wantErr:   true,
			wantErrIs: errExpected,
		},
		{
			name:      "scan error",
			rows:      newRows(nil),
			queryErr:  nil,
			expected:  nil,
			wantErr:   true,
			wantErrIs: nil,
		},
		{
			name:      "rows error",
			rows:      newRows("Ivan").RowError(0, errExpected),
			queryErr:  nil,
			expected:  nil,
			wantErr:   true,
			wantErrIs: errExpected,
		},
	}
}

func runCases(t *testing.T, query string, call func(service db.DBService) ([]string, error)) {
	t.Helper()

	for _, testCase := range testCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			t.Cleanup(func() { _ = mockDB.Close() })

			expectation := mock.ExpectQuery(regexp.QuoteMeta(query))

			if testCase.queryErr != nil {
				expectation.WillReturnError(testCase.queryErr)
			} else {
				expectation.WillReturnRows(testCase.rows)
			}

			names, err := call(db.New(mockDB))

			if testCase.wantErr {
				require.Error(t, err)
				require.Nil(t, names)

				if testCase.wantErrIs != nil {
					require.ErrorIs(t, err, testCase.wantErrIs)
				}
			} else {
				require.NoError(t, err)
				require.Equal(t, testCase.expected, names)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestNew(t *testing.T) {
	t.Parallel()

	mockDB, _, err := sqlmock.New()
	require.NoError(t, err)

	t.Cleanup(func() { _ = mockDB.Close() })

	service := db.New(mockDB)
	require.Equal(t, mockDB, service.DB)
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	runCases(t, queryNames, func(service db.DBService) ([]string, error) {
		return service.GetNames()
	})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	runCases(t, queryUniqueNames, func(service db.DBService) ([]string, error) {
		return service.GetUniqueNames()
	})
}
