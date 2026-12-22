package catalog

type Book struct {
	ID       int
	Title    string
	LoanDays int
}

type Finder interface {
	Lookup(id int) (Book, bool)
}

type Catalog struct {
	books []Book
	index map[int]int
}

func (c *Catalog) Add(id int, title string) bool {
	if id < 0 || title == "" {
		return false
	}
	if c.index == nil {
		c.index = make(map[int]int)
	}
	if _, exists := c.index[id]; exists {
		return false
	}
	c.index[id] = len(c.books)
	c.books = append(c.books, Book{ID: id, Title: title, LoanDays: 0})
	return true
}

func (c *Catalog) Lookup(id int) (Book, bool) {
	pos, ok := c.index[id]
	if !ok {
		return Book{}, false
	}
	return c.books[pos], true
}

func (c *Catalog) Books() []Book {
	out := make([]Book, len(c.books))
	copy(out, c.books)
	return out
}

func ValidPeriod(days int) bool {
	return days >= 1 && days <= 30
}

func (c *Catalog) Borrow(id, days int) string {
	pos, ok := c.index[id]
	if !ok {
		return "MISSING"
	}
	if !ValidPeriod(days) {
		return "INVALID_DAYS"
	}
	if c.books[pos].LoanDays != 0 {
		return "ON_LOAN"
	}
	c.books[pos].LoanDays = days
	return "OK"
}

func (c *Catalog) Return(id int) string {
	pos, ok := c.index[id]
	if !ok {
		return "MISSING"
	}
	if c.books[pos].LoanDays == 0 {
		return "AVAILABLE"
	}
	c.books[pos].LoanDays = 0
	return "OK"
}
