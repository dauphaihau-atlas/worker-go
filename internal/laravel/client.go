package laravel

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

type UserRow struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func NewClient(baseURL string, token string, httpClient *http.Client) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		http:    httpClient,
	}
}

func (c *Client) Started(importID int, totalRows int) error {
	return c.post(fmt.Sprintf("/api/internal/user-imports/%d/started", importID), map[string]int{
		"total_rows": totalRows,
	})
}

func (c *Client) DownloadImportFile(path string) (io.ReadCloser, error) {
	requestURL := c.baseURL + "/api/internal/user-import-files?path=" + url.QueryEscape(path)
	request, err := http.NewRequest(http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "text/csv")
	request.Header.Set("X-Internal-Token", c.token)

	response, err := c.http.Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		response.Body.Close()
		return nil, fmt.Errorf("laravel import file download returned %s", response.Status)
	}

	return response.Body, nil
}

func (c *Client) Chunk(importID int, startRowIndex int, rows []UserRow) error {
	return c.post(fmt.Sprintf("/api/internal/user-imports/%d/chunks", importID), map[string]any{
		"start_row_index": startRowIndex,
		"rows":            rows,
	})
}

func (c *Client) Complete(importID int) error {
	return c.post(fmt.Sprintf("/api/internal/user-imports/%d/complete", importID), map[string]string{})
}

func (c *Client) Fail(importID int, message string) error {
	return c.post(fmt.Sprintf("/api/internal/user-imports/%d/fail", importID), map[string]string{
		"message": message,
	})
}

func (c *Client) post(path string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	request, err := http.NewRequest(http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	request.Header.Set("X-Internal-Token", c.token)

	response, err := c.http.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("laravel callback %s returned %s", path, response.Status)
	}

	return nil
}
