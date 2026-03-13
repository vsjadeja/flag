package flag

import (
	"os"
	"path/filepath"

	"github.com/spf13/pflag"
)

var (
	_ pflag.Value = new(helpValue)
	_ pflag.Value = new(versionValue)

	Help = func() {
		_, _ = os.Stderr.WriteString(`Usage of ` + filepath.Base(os.Args[0]) + ":\n")
		pflag.PrintDefaults()
	}
)

type WrapValue struct {
	pflag.Value
	TypeFn   func() string
	StringFn func() string
	SetFn    func(string) error
}

func (v *WrapValue) Type() string {
	if v.TypeFn != nil {
		return v.TypeFn()
	}
	if v.Value != nil {
		return v.Value.Type()
	}
	return ``
}

func (v *WrapValue) String() string {
	if v.StringFn != nil {
		return v.StringFn()
	}
	if v.Value != nil {
		return v.Value.String()
	}
	return ``
}

func (v *WrapValue) Set(s string) error {
	if v.SetFn != nil {
		return v.SetFn(s)
	}
	if v.Value != nil {
		return v.Value.Set(s)
	}
	return nil
}

type helpValue struct{}

func (v *helpValue) IsBoolFlag() bool { return true }
func (v *helpValue) Type() string     { return `bool` }
func (v *helpValue) String() string   { return `false` }
func (v *helpValue) Set(_ string) error {
	if Help != nil {
		Help()
	}
	os.Exit(0)
	return nil
}

type versionValue struct{}

func (v *versionValue) IsBoolFlag() bool { return true }
func (v *versionValue) Type() string     { return `bool` }
func (v *versionValue) String() string   { return `false` }
func (v *versionValue) Set(_ string) error {
	_, _ = os.Stderr.WriteString(filepath.Base(os.Args[0]) + ` ` + version + ` rev.` +
		revision + ` ` + branch + ` ` + buildTime + "\n")

	os.Exit(0)
	return nil
}
