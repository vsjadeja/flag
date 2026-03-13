package flag

import (
	"errors"
	"reflect"
	"unsafe"

	"github.com/spf13/pflag"
)

type FlagSet = pflag.FlagSet

type Binder interface {
	BindTo(*FlagSet)
}

func Bind(src interface{}) error {
	return BindTo(src, nil)
}

func BindTo(src interface{}, dest *FlagSet) error {
	if dest == nil {
		dest = pflag.CommandLine
	}
	if b, ok := src.(Binder); ok {
		b.BindTo(dest)
		return nil
	}
	typ := reflect.TypeOf(src)
	if typ.Kind() != reflect.Ptr {
		return ErrSrcNotPtr
	}
	if typ = typ.Elem(); typ.Kind() != reflect.Struct {
		return ErrSrcNotPtrToStruct
	}
	val := reflect.ValueOf(src)
	args := []reflect.Value{{}, reflect.ValueOf(dest)}

	for i, n := 0, typ.NumField(); i < n; i++ {
		field := typ.Field(i)
		ftyp := field.Type
		if ftyp.Kind() != reflect.Ptr {
			ftyp = reflect.PtrTo(ftyp)
		}
		if ftyp.Implements(binderReflectType) {
			if field.Type.Kind() == reflect.Ptr {
				ptr := unsafe.Pointer(val.Pointer() + field.Offset)
				if *(*unsafe.Pointer)(ptr) == nil {
					v := make([]byte, field.Type.Elem().Size())
					*(*unsafe.Pointer)(ptr) = unsafe.Pointer(*(**byte)(unsafe.Pointer(&v)))
				}
			}
			if m, ok := ftyp.MethodByName(`BindTo`); ok {
				if args[0] = reflect.Indirect(val).Field(i); args[0].Kind() != reflect.Ptr {
					args[0] = args[0].Addr()
				}
				m.Func.Call(args)
			}
		}
	}
	return nil
}

func structAlloc(ptr unsafe.Pointer, typ reflect.Type) {
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		ftyp, fptr := f.Type, unsafe.Pointer(uintptr(ptr)+f.Offset)

		if ftyp.Kind() == reflect.Ptr {
			ftyp = ftyp.Elem()

			if ftyp.Kind() == reflect.Struct && *(*unsafe.Pointer)(fptr) == nil {
				v := make([]byte, ftyp.Size())
				*(*unsafe.Pointer)(fptr) = unsafe.Pointer(*(**byte)(unsafe.Pointer(&v)))
				fptr = *(*unsafe.Pointer)(fptr)
			}
		}
		if ftyp.Kind() == reflect.Struct {
			structAlloc(fptr, ftyp)
		}
	}
}

var (
	ErrSrcNotPtr         = errors.New(`source is not a pointer`)
	ErrSrcNotPtrToStruct = errors.New(`source is not a pointer to a structure`)

	binderReflectType = reflect.TypeOf((*Binder)(nil)).Elem()
)
