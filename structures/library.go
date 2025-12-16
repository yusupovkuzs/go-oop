package structures

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

type Book struct {
	Title  string
	Author string
	Year   int
	Copies int
}

func (b Book) GetDescription() string {
	return fmt.Sprintf("%s by %s (%d)", b.Title, b.Author, b.Year)
}

type Library struct {
	Books         []Book
	BorrowRecords []BorrowRecord
}

func (l *Library) AddBook(book Book) {
	l.Books = append(l.Books, book)
}

func (l *Library) FindBook(title string) *Book {
	for i := range l.Books {
		if l.Books[i].Title == title {
			return &l.Books[i]
		}
	}
	return nil
}

func (l *Library) BorrowBook(title string) error {
	book := l.FindBook(title)
	if book == nil {
		return errors.New("book not found")
	}
	if book.Copies == 0 {
		return errors.New("no copies available")
	}
	book.Copies--
	l.BorrowRecords = append(l.BorrowRecords, BorrowRecord{Title: title, BorrowedAt: time.Now()})
	return nil
}

func (l *Library) ReturnBook(title string) error {
	book := l.FindBook(title)
	if book == nil {
		return errors.New("book not found")
	}
	book.Copies++
	return nil
}

func (l Library) GetTopPopularBooks(limit int) []Book {
	if limit > len(l.Books) {
		limit = len(l.Books)
	}
	sortedBooks := make([]Book, len(l.Books))
	copy(sortedBooks, l.Books)

	sort.Slice(sortedBooks, func(i, j int) bool {
		return sortedBooks[i].Copies > sortedBooks[j].Copies
	})
	return sortedBooks[:limit]
}

type BorrowRecord struct {
	Title      string
	BorrowedAt time.Time
}

func (l Library) NotificationMessages() []string {
    var messages []string
    for _, b := range l.BorrowRecords {
        if time.Since(b.BorrowedAt) > 30*24*time.Hour {
            msg := fmt.Sprintf("Reminder: The book '%s' is overdue. Please return it as soon as possible.", b.Title)
            messages = append(messages, msg)
        }
    }
    return messages
}

