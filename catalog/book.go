package catalog

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Book struct {
	ID       int
	Title    string
	LoanDays int
}

func (b Book) Available() bool {
	return b.LoanDays == 0
}

func LoadCSV(r io.Reader) ([]Book, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = 3
	header, err := reader.Read()
	if err != nil {
		var parseErr *csv.ParseError
		if errors.As(err, &parseErr) {
			return nil, fmt.Errorf("line %d: expected header id,title,loan_days: %w", parseErr.Line, err)
		}
		return nil, fmt.Errorf("line 1: expected header id,title,loan_days: %w", err)
	}
	headerLine, _ := reader.FieldPos(0)
	if headerLine != 1 || header[0] != "id" || header[1] != "title" || header[2] != "loan_days" {
		return nil, errors.New("line 1: expected header id,title,loan_days")
	}

	var books []Book
	firstSeen := make(map[int]int)
	for {
		record, err := reader.Read()
		if err == io.EOF {
			return books, nil
		}
		if err != nil {
			var parseErr *csv.ParseError
			if errors.As(err, &parseErr) {
				return nil, fmt.Errorf("line %d: %w", parseErr.Line, parseErr.Err)
			}
			return nil, fmt.Errorf("line %d: %w", headerLine+1, err)
		}

		line, _ := reader.FieldPos(0)
		headerLine, _ = reader.FieldPos(len(record) - 1)
		id, err := strconv.Atoi(record[0])
		if err != nil || id < 0 {
			return nil, fmt.Errorf("line %d: invalid id %q", line, record[0])
		}
		if strings.TrimSpace(record[1]) == "" {
			return nil, fmt.Errorf("line %d: empty title", line)
		}
		days, err := strconv.Atoi(record[2])
		if err != nil || days < 0 {
			return nil, fmt.Errorf("line %d: invalid loan_days %q", line, record[2])
		}
		if firstLine, found := firstSeen[id]; found {
			return nil, fmt.Errorf("line %d: duplicate id %d (first seen on line %d)", line, id, firstLine)
		}
		firstSeen[id] = line
		books = append(books, Book{ID: id, Title: record[1], LoanDays: days})
	}
}

func Sequential(books []Book) int {
	count := 0
	for _, book := range books {
		if book.Available() {
			count++
		}
	}
	return count
}
