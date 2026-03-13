package flag

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"unsafe"

	"github.com/spf13/pflag"
)

func Parse() {
	var (
		err error
	)
	if fname, ok := os.LookupEnv(EnvPathVar); ok && fname != `` {
		if err = ParseEnvFile(fname, pflag.CommandLine, nil); err != nil {
			if os.IsNotExist(err) {
				err = ParseEnvFile(filepath.Join(fname, EnvFile), pflag.CommandLine, nil)
				if err != nil && !os.IsNotExist(err) {
					goto _err
				}
			}
			goto _err
		}
	} else if fname, err = os.Getwd(); err == nil {
		err = ParseEnvFile(filepath.Join(fname, EnvFile), pflag.CommandLine, nil)
		if err != nil && !os.IsNotExist(err) {
			goto _err
		}
	}
	if err = ParseEnveron(os.Environ(), pflag.CommandLine, nil); err != nil {
		goto _err
	}
	pflag.Parse()

	return
_err:
	fmt.Println(err)
	os.Exit(2)
}

func ParseEnveron(envs []string, fset *pflag.FlagSet, mutate EnvMutateFunc) (err error) {
	for _, env := range envs {
		if len(env) > len(EnvPrefix) && env[0] == EnvPrefix[0] && env[1] == EnvPrefix[1] {
			if err = parseRow([]byte(env[len(EnvPrefix):]), fset, mutate); err != nil {
				return
			}
		}
	}
	return
}

func ParseEnvFile(fname string, fset *pflag.FlagSet, mutate EnvMutateFunc) error {
	f, err := os.Open(fname)
	if err != nil {
		return err
	}
	defer f.Close()

	s := bufio.NewScanner(f)
	for s.Scan() {
		if row := s.Bytes(); len(row) > len(EnvPrefix) && row[0] == EnvPrefix[0] && row[1] == EnvPrefix[1] {
			row = row[len(EnvPrefix):]
			b := make([]byte, len(row))
			copy(b, row)

			if err = parseRow(b, fset, mutate); err != nil {
				return err
			}
		}
	}
	return s.Err()
}

func parseRow(row []byte, fset *pflag.FlagSet, mutate EnvMutateFunc) error {
	if n := bytes.IndexByte(row, '='); n > 0 {
		if mutate == nil {
			mutate = EnvMutate
		}
		if k, v := mutate(bytes.TrimSpace(row[:n]), bytes.TrimSpace(row[n+1:])); len(k) > 0 && len(v) > 0 {
			if f := fset.Lookup(*(*string)(unsafe.Pointer(&k))); f != nil && !f.Changed {
				if err := f.Value.Set(*(*string)(unsafe.Pointer(&v))); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type EnvMutateFunc func(key, value []byte) (mutatedKey, mutatedValue []byte)

func EnvMutate(key, value []byte) ([]byte, []byte) {
	if len(key) == 0 {
		return key, value
	}
	return NormalizeName(key), value
}

func NormalizeName(b []byte) []byte {
	var (
		j    int
		c, p byte
	)
	_ = b[:len(b)] // BCE hint

	for i := 0; i < len(b); i++ {
		switch c = b[i]; c {
		case '-':
			if p == '-' || j == 0 {
				continue
			}
			b[j] = '-'
			p = b[j]
			j++
		case '_':
			if p != '-' && j > 0 {
				b[j] = '-'
				p = b[j]
				j++
			}
		default:
			if 'A' <= c && c <= 'Z' {
				b[j] = c | ' '
			} else {
				b[j] = c
			}
			p = b[j]
			j++
		}
	}
	if p == '-' {
		j--
	}
	return b[:j]
}
