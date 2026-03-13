package flag

import (
	"bytes"
	"strconv"
	"testing"

	"github.com/spf13/pflag"
)

type enveronContext struct {
	Listen  string
	Verbose int
}

func TestParseEnveron(t *testing.T) {
	exp, out := enveronContext{`:7010`, 5}, enveronContext{}
	envs := []string{
		`SHELL=/bin/bash`,
		`HOME=/root`,
		EnvPrefix + `_LISTEN=` + exp.Listen,
		`LANG=en_US.UTF-8`,
		EnvPrefix + `_VERBOSE=` + strconv.FormatInt(int64(exp.Verbose), 10),
	}
	fset := pflag.NewFlagSet(`test`, pflag.ContinueOnError)
	fset.StringVar(&out.Listen, `listen`, `localhost`, `listen address`)
	fset.CountVar(&out.Verbose, `verbose`, `verbosity level`)

	if err := ParseEnveron(envs, fset, nil); err != nil {
		t.Error(err)
	}
	if out.Listen != exp.Listen {
		t.Errorf("mismatched values\n\tExp: %q\n\tGot: %q\n", exp.Listen, out.Listen)
	}
	if out.Verbose != exp.Verbose {
		t.Errorf("mismatched values\n\tExp: %d\n\tGot: %d\n", exp.Verbose, out.Verbose)
	}
}

func TestNormalizeName(t *testing.T) {
	cases := [...]struct {
		name string
		in   []byte
		exp  []byte
	}{
		{``, []byte(`GOPATH`), []byte(`gopath`)},
		{``, []byte(`GO_PATH`), []byte(`go-path`)},
		{``, []byte(`GO__PATH`), []byte(`go-path`)},
		{``, []byte(`_GO_PATH_`), []byte(`go-path`)},
		{``, []byte(`__GO__PATH__`), []byte(`go-path`)},
		{``, []byte(`GO-PATH`), []byte(`go-path`)},
		{``, []byte(`GO--PATH`), []byte(`go-path`)},
		{``, []byte(`-GO-PATH-`), []byte(`go-path`)},
		{``, []byte(`--GO--PATH--`), []byte(`go-path`)},
		{``, []byte(`-_GO-_-PATH_-`), []byte(`go-path`)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := append([]byte{}, c.in...)
			if out := NormalizeName(in); bytes.Compare(out, c.exp) != 0 {
				t.Errorf("\n\tFor: %s\n\tExp: %s\n\tGot: %s\n", c.in, c.exp, out)
			}
		})
	}
}
