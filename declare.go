package flag

import (
	"net"
	"time"

	"github.com/spf13/pflag"
)

func Declare(ptr, value interface{}, name, shorthand, usage string) {
	DeclareIn(pflag.CommandLine, ptr, value, name, shorthand, usage)
}

func DeclareIn(f *FlagSet, ptr, value interface{}, name, shorthand, usage string) {
	if f == nil {
		f = pflag.CommandLine
	}
	vf, vi, t := .0, 0, uint8(0)

	switch v := value.(type) {
	case int:
		vi, t = v, 1
	case float64:
		vf, t = v, 2
	}
	switch p := ptr.(type) {
	case *bool:
		f.BoolVarP(p, name, shorthand, value.(bool), usage)
	case *[]bool:
		f.BoolSliceVarP(p, name, shorthand, value.([]bool), usage)
	case *[]byte:
		f.BytesBase64VarP(p, name, shorthand, value.([]byte), usage)
	case *float32:
		switch t {
		case 1:
			value = float32(vi)
		case 2:
			value = float32(vf)
		}
		f.Float32VarP(p, name, shorthand, value.(float32), usage)
	case *[]float32:
		f.Float32SliceVarP(p, name, shorthand, value.([]float32), usage)
	case *float64:
		f.Float64VarP(p, name, shorthand, value.(float64), usage)
	case *[]float64:
		f.Float64SliceVarP(p, name, shorthand, value.([]float64), usage)
	case *int:
		f.IntVarP(p, name, shorthand, value.(int), usage)
	case *[]int:
		f.IntSliceVarP(p, name, shorthand, value.([]int), usage)
	case *int8:
		if t == 1 {
			value = int8(vi)
		}
		f.Int8VarP(p, name, shorthand, value.(int8), usage)
	case *int16:
		if t == 1 {
			value = int16(vi)
		}
		f.Int16VarP(p, name, shorthand, value.(int16), usage)
	case *int32:
		if t == 1 {
			value = int32(vi)
		}
		f.Int32VarP(p, name, shorthand, value.(int32), usage)
	case *[]int32:
		f.Int32SliceVarP(p, name, shorthand, value.([]int32), usage)
	case *int64:
		if t == 1 {
			value = int64(vi)
		}
		f.Int64VarP(p, name, shorthand, value.(int64), usage)
	case *[]int64:
		f.Int64SliceVarP(p, name, shorthand, value.([]int64), usage)
	case *string:
		f.StringVarP(p, name, shorthand, value.(string), usage)
	case *[]string:
		f.StringSliceVarP(p, name, shorthand, value.([]string), usage)
	case *uint:
		if t == 1 {
			value = uint(vi)
		}
		f.UintVarP(p, name, shorthand, value.(uint), usage)
	case *uint8:
		if t == 1 {
			value = uint8(vi)
		}
		f.Uint8VarP(p, name, shorthand, value.(uint8), usage)
	case *uint16:
		if t == 1 {
			value = uint16(vi)
		}
		f.Uint16VarP(p, name, shorthand, value.(uint16), usage)
	case *uint32:
		if t == 1 {
			value = uint32(vi)
		}
		f.Uint32VarP(p, name, shorthand, value.(uint32), usage)
	case *uint64:
		if t == 1 {
			value = uint64(vi)
		}
		f.Uint64VarP(p, name, shorthand, value.(uint64), usage)
	case *map[string]int:
		f.StringToIntVarP(p, name, shorthand, value.(map[string]int), usage)
	case *map[string]int64:
		f.StringToInt64VarP(p, name, shorthand, value.(map[string]int64), usage)
	case *map[string]string:
		f.StringToStringVarP(p, name, shorthand, value.(map[string]string), usage)
	case *time.Duration:
		switch t {
		case 1:
			value = time.Duration(vi)
		case 2:
			value = time.Duration(vf)
		}
		f.DurationVarP(p, name, shorthand, value.(time.Duration), usage)
	case *[]time.Duration:
		f.DurationSliceVarP(p, name, shorthand, value.([]time.Duration), usage)
	case *net.IP:
		f.IPVarP(p, name, shorthand, value.(net.IP), usage)
	case *[]net.IP:
		f.IPSliceVarP(p, name, shorthand, value.([]net.IP), usage)
	case *net.IPMask:
		f.IPMaskVarP(p, name, shorthand, value.(net.IPMask), usage)
	case *net.IPNet:
		f.IPNetVarP(p, name, shorthand, value.(net.IPNet), usage)
	default:
		panic(`unsupported flag type`)
	}
}
