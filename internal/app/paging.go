package app

// DefaultPageSize is how many rows a list shows per page.
const DefaultPageSize = 50

// Paged is one page of a longer list.
type Paged[T any] struct {
	Items []T
	Total int // rows across all pages
	Page  int // 1-based
	Size  int
}

func newPaged[T any](page, size int) Paged[T] {
	if size <= 0 || size > 200 {
		size = DefaultPageSize
	}
	if page < 1 {
		page = 1
	}
	return Paged[T]{Page: page, Size: size}
}

func (p Paged[T]) offset() int { return (p.Page - 1) * p.Size }

// Pages is the number of pages (at least 1).
func (p Paged[T]) Pages() int {
	if p.Total <= 0 {
		return 1
	}
	return (p.Total + p.Size - 1) / p.Size
}
func (p Paged[T]) HasPrev() bool { return p.Page > 1 }
func (p Paged[T]) HasNext() bool { return p.Page < p.Pages() }
func (p Paged[T]) Prev() int     { return p.Page - 1 }
func (p Paged[T]) Next() int     { return p.Page + 1 }

// From and To are the 1-based row numbers shown ("51–100 of 230").
func (p Paged[T]) From() int {
	if p.Total == 0 {
		return 0
	}
	return p.offset() + 1
}
func (p Paged[T]) To() int { return p.offset() + len(p.Items) }
