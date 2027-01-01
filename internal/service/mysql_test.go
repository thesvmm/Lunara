package service

import (
	"strings"
	"testing"
)

func TestMySQLError(t *testing.T) {
	tests := map[string]struct{ log, want string }{
		"first error": {
			"2027-01-01T12:00:00Z 0 [Warning] [MY-1] [Server] old\n" +
				"2027-01-01T12:00:00Z 0 [ERROR] [MY-2] [Server] unknown variable 'a=1'.\n" +
				"2027-01-01T12:00:00Z 0 [ERROR] [MY-3] [Server] Aborting\n",
			"unknown variable 'a=1'.",
		},
		"missing library on Linux": {
			"/bin/mysqld: error while loading shared libraries: libaio.so.1: cannot open shared object file\n",
			"/bin/mysqld: error while loading shared libraries: libaio.so.1: cannot open shared object file",
		},
		"old macOS": {
			"dyld[123]: Symbol not found: _example\n  Referenced from: mysqld\n",
			"dyld[123]: Symbol not found: _example",
		},
		"no error": {"2027-01-01T12:00:00Z 0 [System] [MY-1] [Server] hello\n", ""},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mysqlError(strings.NewReader(test.log)); got != test.want {
				t.Errorf("expected %q, got %q", test.want, got)
			}
		})
	}
}
