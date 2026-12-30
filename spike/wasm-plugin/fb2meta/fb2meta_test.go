package fb2meta

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestRead(t *testing.T) {
	got, err := Read(bytes.NewReader(Sample(0)))
	if err != nil {
		t.Fatal(err)
	}

	want := Meta{Title: "A Book for the Spike", Authors: []string{"Ada B. Example", "Карл Пример"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestReadNoDescription(t *testing.T) {
	if _, err := Read(strings.NewReader("<FictionBook/>")); err == nil {
		t.Error("no error for a book without a description")
	}
}
