package query

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
)

type secretResponse struct {
	Data struct {
		Data json.RawMessage `json:"data"`
	} `json:"data"`
}

func CloseResponseBody(response *http.Response) error {
	if err := response.Body.Close(); err != nil {
		return &operationError{operation: ErrCloseResponse, cause: err}
	}

	return nil
}

func DecodeResponse(body io.Reader, destination any) error {
	var response secretResponse

	if err := json.NewDecoder(body).Decode(&response); err != nil {
		return &operationError{operation: ErrDecodeResponse, cause: err}
	}

	return decodeRecord(response.Data.Data, destination)
}

func decodeRecord(contents json.RawMessage, destination any) error {
	record := bytes.TrimSpace(contents)

	if len(record) <= 2 || record[0] != '{' {
		return ErrInvalidRecord
	}

	if len(bytes.TrimSpace(record[1:len(record)-1])) == 0 {
		return ErrInvalidRecord
	}

	if err := json.Unmarshal(record, destination); err != nil {
		return &operationError{operation: ErrDecodeRecord, cause: err}
	}

	return nil
}
