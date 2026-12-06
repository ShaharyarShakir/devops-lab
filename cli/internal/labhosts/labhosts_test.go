package labhosts

import (
	"reflect"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	hosts, err := Parse([]byte(`
hosts:
  zeta:
    port: 2231
    user: learner
    groups: [web, linux, web]
  alpha:
    port: 2230
`))
	if err != nil {
		t.Fatal(err)
	}
	want := []Host{
		{Name: "alpha", Port: 2230, Groups: []string{"linux"}},
		{Name: "zeta", Port: 2231, Groups: []string{"linux", "web"}},
	}
	if !reflect.DeepEqual(hosts, want) {
		t.Errorf("got %+v", hosts)
	}
}

func TestParseErrors(t *testing.T) {
	for _, c := range []struct{ name, yaml, want string }{
		{"bad name", "hosts:\n  Atlas:\n    port: 2226\n", `invalid host name "Atlas"`},
		{"long name", "hosts:\n  " + strings.Repeat("a", 64) + ":\n    port: 2226\n", "invalid host name"},
		{"no port", "hosts:\n  atlas:\n    user: learner\n", "atlas has no port"},
		{"bad port", "hosts:\n  atlas:\n    port: 70000\n", "invalid port 70000"},
		{"port text", "hosts:\n  atlas:\n    port: abc\n", "fix the file"},
		{"same port", "hosts:\n  b:\n    port: 2226\n  a:\n    port: 2226\n", "hosts a and b both use port 2226"},
		{"empty group", "hosts:\n  atlas:\n    port: 2226\n    groups: ['']\n", "empty group"},
		// What the Bash remove-host leaves behind when it removes vaultbox.
		{"remove-host leftovers", "hosts:\n  ledger:\n    port: 2228\n    groups:\n      - linux\n    groups:\n      - secrets\n", "already defined"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := Parse([]byte(c.yaml))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want an error containing %q", err, c.want)
			}
		})
	}
}
