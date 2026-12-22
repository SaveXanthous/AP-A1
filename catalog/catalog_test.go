package catalog_test

import (
	"example.com/assignment1/catalog"
	"testing"
)

func TestAddAndLookup(t *testing.T) {
	var c catalog.Catalog
	if !c.Add(42, "Dune") || c.Add(42, "Other") {
		t.Fatal("add 42 once and reject its duplicate")
	}
	b, ok := c.Lookup(42)
	if !ok || b != (catalog.Book{ID: 42, Title: "Dune"}) {
		t.Fatalf("first record changed or missing: %v %v", b, ok)
	}
	if b, ok := c.Lookup(99); ok || b != (catalog.Book{}) {
		t.Fatalf("lookup miss returned %v %v", b, ok)
	}
}

func TestPeriod(t *testing.T) {
	for _, tc := range []struct {
		days int
		want bool
	}{{-1, false}, {0, false}, {1, true}, {14, true}, {30, true}, {31, false}} {
		if catalog.ValidPeriod(tc.days) != tc.want {
			t.Errorf("ValidPeriod(%d) should be %v", tc.days, tc.want)
		}
	}
}

func TestLoanCycle(t *testing.T) {
	var c catalog.Catalog
	c.Add(7, "Solaris")
	if got := c.Borrow(7, 30); got != "OK" {
		t.Fatalf("first loan: %s", got)
	}
	if got := c.Borrow(7, 14); got != "ON_LOAN" {
		t.Fatalf("repeat loan: %s", got)
	}
	if b, ok := c.Lookup(7); !ok || b.LoanDays != 30 {
		t.Fatal("the first loan must remain active for 30 days")
	}
	if got := c.Return(7); got != "OK" {
		t.Fatalf("return: %s", got)
	}
	if b, ok := c.Lookup(7); !ok || b.LoanDays != 0 {
		t.Fatal("returned book should be available")
	}
}

func TestOrderAndCopy(t *testing.T) {
	var c catalog.Catalog
	c.Add(42, "Dune")
	c.Add(7, "Solaris")
	view := c.Books()
	if len(view) != 2 || view[0].ID != 42 || view[1].ID != 7 {
		t.Fatal("expected 42, then 7")
	}
	view[0].Title = "Edited"
	if b, _ := c.Lookup(42); b.Title != "Dune" {
		t.Fatal("Books exposed internal data")
	}
}

func TestEdgeCasesAndValidation(t *testing.T) {
	var c catalog.Catalog

	if b, ok := c.Lookup(0); ok || b != (catalog.Book{}) {
		t.Fatalf("empty catalog Lookup(0) = %v, %v; want zero, false", b, ok)
	}
	if got := c.Borrow(0, 10); got != "MISSING" {
		t.Fatalf("empty catalog Borrow(0, 10) = %q; want MISSING", got)
	}
	if got := c.Return(0); got != "MISSING" {
		t.Fatalf("empty catalog Return(0) = %q; want MISSING", got)
	}

	if c.Add(-1, "Dune") {
		t.Fatal("Add(-1, ...) should return false")
	}
	if c.Add(1, "") {
		t.Fatal("Add(1, \"\") should return false")
	}
	if !c.Add(0, "Dune") {
		t.Fatal("Add(0, \"Dune\") should succeed")
	}
	if !c.Add(5, "Dune") {
		t.Fatal("Add(5, \"Dune\") should succeed with shared title")
	}

	if b, ok := c.Lookup(0); !ok || b != (catalog.Book{ID: 0, Title: "Dune", LoanDays: 0}) {
		t.Fatalf("Lookup(0) = %v, %v; want ID 0 book", b, ok)
	}

	view := c.Books()
	view[0], view[1] = view[1], view[0]
	after := c.Books()
	if len(after) != 2 || after[0].ID != 0 || after[1].ID != 5 {
		t.Fatalf("Books() internal order modified: %v", after)
	}

	if got := c.Borrow(999, 0); got != "MISSING" {
		t.Fatalf("Borrow(999, 0) = %q; want MISSING", got)
	}

	if got := c.Borrow(0, 1); got != "OK" {
		t.Fatalf("Borrow(0, 1) = %q; want OK", got)
	}
	if got := c.Return(0); got != "OK" {
		t.Fatalf("Return(0) = %q; want OK", got)
	}
	if got := c.Borrow(0, 15); got != "OK" {
		t.Fatalf("re-borrow Borrow(0, 15) = %q; want OK", got)
	}
}

func TestAdditionalChecks(t *testing.T) {
	var c catalog.Catalog
	c.Add(7, "Solaris")
	c.Add(42, "Dune")

	if got := c.Borrow(7, 30); got != "OK" {
		t.Fatalf("setup Borrow(7, 30) = %q; want OK", got)
	}
	if got := c.Borrow(7, 0); got != "INVALID_DAYS" {
		t.Fatalf("Borrow(7, 0) while on loan = %q; want INVALID_DAYS", got)
	}
	if b, ok := c.Lookup(7); !ok || b.LoanDays != 30 {
		t.Fatalf("book 7 state changed after rejected borrow: %v, %v", b, ok)
	}

	if got := c.Borrow(42, 14); got != "OK" {
		t.Fatalf("setup Borrow(42, 14) = %q; want OK", got)
	}
	if got := c.Return(42); got != "OK" {
		t.Fatalf("first Return(42) = %q; want OK", got)
	}
	if got := c.Return(42); got != "AVAILABLE" {
		t.Fatalf("second Return(42) = %q; want AVAILABLE", got)
	}
	if b, ok := c.Lookup(42); !ok || b.LoanDays != 0 {
		t.Fatalf("book 42 state changed after second return: %v, %v", b, ok)
	}
}
