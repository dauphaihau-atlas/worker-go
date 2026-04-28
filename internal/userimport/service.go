package userimport

import (
	"context"
	"fmt"
	"io"

	"atlas/worker-go/internal/laravel"
)

type CallbackClient interface {
	Started(importID int, totalRows int) error
	DownloadImportFile(path string) (io.ReadCloser, error)
	Chunk(importID int, startRowIndex int, rows []laravel.UserRow) error
	Complete(importID int) error
	Fail(importID int, message string) error
}

type Service struct {
	chunkSize int
	callbacks CallbackClient
}

func NewService(chunkSize int, callbacks CallbackClient) *Service {
	if chunkSize < 1 {
		chunkSize = 500
	}
	return &Service{
		chunkSize: chunkSize,
		callbacks: callbacks,
	}
}

func (s *Service) Process(ctx context.Context, request StartRequest) error {
	err := s.process(ctx, request)
	if err != nil {
		if failErr := s.callbacks.Fail(request.ImportID, err.Error()); failErr != nil {
			return fmt.Errorf("%w; fail callback also failed: %v", err, failErr)
		}
		return err
	}
	return nil
}

func (s *Service) process(ctx context.Context, request StartRequest) error {
	countStream, err := s.callbacks.DownloadImportFile(request.FilePath)
	if err != nil {
		return err
	}
	totalRows, headerMap, err := CountRows(countStream)
	closeErr := countStream.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if totalRows == 0 {
		return fmt.Errorf("CSV file contains no data rows")
	}

	if err := s.callbacks.Started(request.ImportID, totalRows); err != nil {
		return err
	}

	file, err := s.callbacks.DownloadImportFile(request.FilePath)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := NewCSVReader(file)
	if _, err := reader.Read(); err != nil {
		return err
	}

	rows := make([]laravel.UserRow, 0, s.chunkSize)
	rowIndex := 2
	chunkStartRow := 2

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		record, err := reader.Read()
		if IsEOF(err) {
			break
		}
		if err != nil {
			return err
		}
		if IsEmptyRecord(record) {
			rowIndex++
			continue
		}

		rows = append(rows, laravel.UserRow{
			Name:     Cell(record, headerMap["name"]),
			Email:    Cell(record, headerMap["email"]),
			Password: Cell(record, headerMap["password"]),
		})

		if len(rows) >= s.chunkSize {
			if err := s.callbacks.Chunk(request.ImportID, chunkStartRow, rows); err != nil {
				return err
			}
			rows = make([]laravel.UserRow, 0, s.chunkSize)
			chunkStartRow = rowIndex + 1
		}

		rowIndex++
	}

	if len(rows) > 0 {
		if err := s.callbacks.Chunk(request.ImportID, chunkStartRow, rows); err != nil {
			return err
		}
	}

	return s.callbacks.Complete(request.ImportID)
}
