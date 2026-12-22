# Assignment 1. Library loans in Go

## Student notes

### Student
- Zhumatayev Diyar
- SE-2517 
- https://github.com/SaveXanthous/SaveXanthous/AP-A1

### Run & test
```bash
go test -v ./...
go run .
```

### Slice vs. map
```go
type Catalog struct {
	books []Book      // keeps insertion order for Books()
	index map[int]int // ID -> slice index for O(1) lookup
}
```

### Missing ID vs. index 0
```go
pos, ok := c.index[id]
if !ok {
	return Book{}, false
}
return c.books[pos], true
```
`ok` distinguishes index `0` (`ok == true`) from a missing ID or `nil` map (`ok == false`).

### Deferred calls
```go
defer fmt.Println("CLOSED")  // runs 2nd (last)
defer printSummary(&library) // runs 1st (LIFO), reads final state via pointer
```

### Sources & AI acknowledgement
Based on `Assignment_1_Go_Basics.pdf` and the official Go documentation. AI was used in the preparation of the `README.md` file. Also includes questions regarding the Go programming language.