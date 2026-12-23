package handlers

import (
	"encoding/json"
	"io"
)

func jsonEncode(w io.Writer, value any) error {
	return json.NewEncoder(w).Encode(value)
}

func jsonEncodeValue(w io.Writer, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	_, err = w.Write(data)
	return err
}
