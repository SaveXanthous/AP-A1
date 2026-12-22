package main

import (
	"fmt"

	"example.com/assignment1/catalog"
)

func describe(f catalog.Finder, id int) string {
	b, ok := f.Lookup(id)
	if !ok {
		return fmt.Sprintf("%d MISSING", id)
	}
	if b.LoanDays == 0 {
		return fmt.Sprintf("%d %s AVAILABLE", b.ID, b.Title)
	}
	return fmt.Sprintf("%d %s LOAN %d", b.ID, b.Title, b.LoanDays)
}

func printSummary(library *catalog.Catalog) {
	books := library.Books()
	available := 0
	onLoan := 0
	for _, b := range books {
		if b.LoanDays == 0 {
			available++
		} else {
			onLoan++
		}
	}
	fmt.Printf("TOTAL %d AVAILABLE %d ON_LOAN %d\n", len(books), available, onLoan)
}

func main() {
	var library catalog.Catalog
	defer fmt.Println("CLOSED")
	defer printSummary(&library)

	fmt.Println("ADD 42", library.Add(42, "Dune"))
	fmt.Println("ADD 7", library.Add(7, "Solaris"))
	fmt.Println("ADD 42", library.Add(42, "Other"))
	fmt.Println("ADD 0", library.Add(0, "Dune"))

	fmt.Println("BORROW 42 14", library.Borrow(42, 14))
	fmt.Println("BORROW 42 7", library.Borrow(42, 7))
	fmt.Println("BORROW 7 0", library.Borrow(7, 0))
	fmt.Println("BORROW 99 10", library.Borrow(99, 10))
	fmt.Println("BORROW 7 30", library.Borrow(7, 30))

	fmt.Printf("RETURN %d %s\n", 42, library.Return(42))

	for _, b := range library.Books() {
		fmt.Println(describe(&library, b.ID))
	}
	fmt.Println(describe(&library, 99))
}
