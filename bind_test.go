package flag

import (
	"fmt"
	"reflect"
	"testing"
	"unsafe"

	"github.com/spf13/pflag"
)

type TestSet struct {
	CommonSet
	*DatabaseSet // the pointer is optional and is only used here for the test
	KafkaSet
}

type TestSetWithOwnBind struct {
	TestSet
}

func (s *TestSetWithOwnBind) BindTo(dest *FlagSet) {
	if s.DatabaseSet == nil {
		s.DatabaseSet = new(DatabaseSet)
	}
	s.CommonSet.BindTo(dest)
	s.DatabaseSet.BindTo(dest)
	s.KafkaSet.BindTo(dest)
}

func bindCheck(t *testing.T, f *FlagSet) {
	if f.Lookup(CommonDebugFlag) == nil {
		t.Error(`CommonSet is not tied`)
	}
	if f.Lookup(DatabaseAddressFlag) == nil {
		t.Error(`DatabaseSet is not tied`)
	}
	if f.Lookup(KafkaBrokersFlag) == nil {
		t.Error(`KafkaSet is not tied`)
	}
}

func TestBindTo(t *testing.T) {
	f := pflag.NewFlagSet(`test`, pflag.ContinueOnError)
	s := new(TestSet)
	if err := BindTo(s, f); err != nil {
		t.Error(err)
	}
	s.DatabaseSet.Password = `test`
	bindCheck(t, f)
}

func TestOwnBindTo(t *testing.T) {
	f := pflag.NewFlagSet(`test`, pflag.ContinueOnError)
	if err := BindTo(new(TestSetWithOwnBind), f); err != nil {
		t.Error(err)
	}
	bindCheck(t, f)
}

type TestA struct {
	A string
	B *TestB
	C int
}

type TestB struct {
	A string
	C *TestC
}

type TestC struct {
	A string
	D *[]string
}

func Test1(t *testing.T) {
	a := &TestA{}
	typ := reflect.TypeOf(a)
	structAlloc(unsafe.Pointer(a), typ.Elem())
	if a.B == nil {
		fmt.Println(`a.B == nil`)
	}
	if a.B.C == nil {
		fmt.Println(`a.B.C == nil`)
	}
	if a.B.C.D == nil {
		fmt.Println(`a.B.C.D == nil`)
	}
}
