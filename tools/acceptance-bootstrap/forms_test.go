package main

import (
	"net/url"
	"os"
	"reflect"
	"testing"

	"golang.org/x/net/html"
)

func TestGatherFormPreservesSuccessfulFields(t *testing.T) {
	file, err := os.Open("testdata/form-fields.html")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	doc, err := html.Parse(file)
	if err != nil {
		t.Fatal(err)
	}
	got := url.Values{}
	gatherForm(doc, got)
	want := url.Values{
		"__csrf_magic": {"token"},
		"checked":      {"yes"},
		"choice":       {"yes"},
		"first":        {"default"},
		"selected":     {"second"},
		"description":  {"retained & decoded"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("form values = %#v, want %#v", got, want)
	}
}
