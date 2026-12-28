package client

import (
	"fmt"
	"reflect"
	"strconv"

	"github.com/spf13/pflag"
)

// command is words followed by every flag of v, each as --name=value, so empty values and values
// starting with a dash survive.
func command(v any, words ...string) []string {
	rv := reflect.ValueOf(v)
	for _, f := range fields(rv.Type()) {
		val := rv.FieldByIndex(f.Index)
		var s string
		switch val.Kind() {
		case reflect.String:
			s = val.String()
		case reflect.Int:
			s = strconv.FormatInt(val.Int(), 10)
		default:
			panic(fmt.Sprintf("client: %s.%s: unsupported flag type %s", rv.Type(), f.Name, val.Kind()))
		}
		words = append(words, "--"+f.Tag.Get("flag")+"="+s)
	}
	return words
}

// Bind registers a flag in fs for every field of *v, writing parsed values into it, and returns
// the flags' names so the command can mark them all required.
func Bind(fs *pflag.FlagSet, v any) []string {
	rv := reflect.ValueOf(v).Elem()
	var names []string
	for _, f := range fields(rv.Type()) {
		name, usage := f.Tag.Get("flag"), f.Tag.Get("usage")
		switch p := rv.FieldByIndex(f.Index).Addr().Interface().(type) {
		case *string:
			fs.StringVar(p, name, "", usage)
		case *int:
			fs.IntVar(p, name, 0, usage)
		default:
			panic(fmt.Sprintf("client: %s.%s: unsupported flag type %T", rv.Type(), f.Name, p))
		}
		names = append(names, name)
	}
	return names
}

// fields are t's fields with a flag tag, in order.
func fields(t reflect.Type) []reflect.StructField {
	var out []reflect.StructField
	for i := range t.NumField() {
		if f := t.Field(i); f.Tag.Get("flag") != "" {
			out = append(out, f)
		}
	}
	return out
}
