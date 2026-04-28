package userimport

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

var requiredHeaders = []string{"name", "email", "password"}

func NewCSVReader(r io.Reader) *csv.Reader {
	reader := csv.NewReader(r)
	reader.TrimLeadingSpace = true
	reader.ReuseRecord = true
	return reader
}

func CountRows(r io.Reader) (int, map[string]int, error) {
	reader := NewCSVReader(r)
	header, err := reader.Read()
	if err == io.EOF {
		return 0, nil, fmt.Errorf("empty CSV file")
	}
	if err != nil {
		return 0, nil, err
	}

	headerMap, err := HeaderMap(header)
	if err != nil {
		return 0, nil, err
	}

	totalRows := 0
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return 0, nil, err
		}
		if !IsEmptyRecord(record) {
			totalRows++
		}
	}

	return totalRows, headerMap, nil
}

func HeaderMap(headers []string) (map[string]int, error) {
	result := make(map[string]int, len(headers))
	for index, header := range headers {
		key := strings.ToLower(strings.TrimSpace(header))
		if key != "" {
			result[key] = index
		}
	}

	for _, required := range requiredHeaders {
		if _, ok := result[required]; !ok {
			return nil, fmt.Errorf("invalid or missing CSV headers. Required: name, email, password")
		}
	}

	return result, nil
}

func IsEmptyRecord(record []string) bool {
	for _, cell := range record {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}

func Cell(record []string, index int) string {
	if index < 0 || index >= len(record) {
		return ""
	}
	return record[index]
}

func IsEOF(err error) bool {
	return err == io.EOF
}
