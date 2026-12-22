package main

import (
	"example.com/assignment1/catalog"
	"testing"
)

type oneBook struct{}

func (oneBook) Lookup(id int) (catalog.Book, bool) {
	if id != 3 {
		return catalog.Book{}, false
	}
	return catalog.Book{ID: 3, Title: "Solaris", LoanDays: 12}, true
}
func TestDescribeUsesFinder(t *testing.T) {
	if got := describe(oneBook{}, 3); got != "3 Solaris LOAN 12" {
		t.Errorf("unexpected loan display %q", got)
	}
	if got := describe(oneBook{}, 9); got != "9 MISSING" {
		t.Errorf("unexpected missing display %q", got)
	}
}
