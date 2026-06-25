package store

import "encoding/json"

const jsonIndent = "  "

func marshalJSON(v any) ([]byte, error) {
	data, err := json.MarshalIndent(v, "", jsonIndent)
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}
