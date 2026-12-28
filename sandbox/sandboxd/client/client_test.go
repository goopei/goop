package client

import (
	"errors"
	"os"
	"reflect"
	"testing"

	"github.com/spf13/pflag"
)

// Each command's Args, parsed by flags Bind registers, gives back the same struct: the two halves
// of the contract agree, empty values and values starting with a dash included.
func TestArgsRoundTrip(t *testing.T) {
	for _, want := range []any{
		VSCodeInstall{Version: "1.2.3", SHA256: "abc"},
		Start{VSCodeVersion: "1.2.3", VSCodePort: 3000, VSCodeFolder: "", ACPPort: 3001, TerminalPort: 3002},
		Connections{VSCodePort: 3000, ACPPort: 3001, TerminalPort: 3002},
		RepoClone{Repo: "o/r", Ref: "-weird", Dir: "repo"},
		ACPD{Port: 3001},
	} {
		args := want.(interface{ Args() []string }).Args()
		got := reflect.New(reflect.TypeOf(want))
		fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
		names := Bind(fs, got.Interface())
		if err := fs.Parse(args); err != nil {
			t.Fatalf("%T: parse %q: %v", want, args, err)
		}
		if !reflect.DeepEqual(got.Elem().Interface(), want) {
			t.Errorf("%T: round trip of %q = %+v, want %+v", want, args, got.Elem().Interface(), want)
		}
		if len(names) != reflect.TypeOf(want).NumField() {
			t.Errorf("%T: Bind registered %v, want a flag per field", want, names)
		}
	}
}

func TestArgsWords(t *testing.T) {
	got := Start{VSCodePort: 1}.RunArgs()
	if got[0] != "run" || got[2] != "--vscode-port=1" {
		t.Errorf("RunArgs = %q", got)
	}
}

// acpd's checked-in flags must be what ACPD generates today; run go generate here to update them.
func TestACPDTypeScriptIsCurrent(t *testing.T) {
	have, err := os.ReadFile("../../acpd/src/flags.gen.ts")
	if errors.Is(err, os.ErrNotExist) {
		t.Skip("acpd is not beside sandboxd here")
	}
	if err != nil {
		t.Fatal(err)
	}
	if string(have) != ACPDTypeScript() {
		t.Error("sandbox/acpd/src/flags.gen.ts is stale: run go generate in sandbox/sandboxd/client")
	}
}
