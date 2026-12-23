package client

import (
	"encoding/json"
	"fmt"
)

// decodeListResponse decodes a list endpoint response body.
//
// The API returns list responses as a bare JSON array (which may be null).
// Older responses wrapped the array as {"items": [...]}, so that form is
// still accepted as a fallback. A null or missing list decodes to an empty
// slice.
func decodeListResponse[T any](body []byte) ([]T, error) {
	var items []T
	if err := json.Unmarshal(body, &items); err == nil {
		if items == nil {
			items = []T{}
		}
		return items, nil
	}

	var wrapped struct {
		Items []T `json:"items"`
	}
	if err := json.Unmarshal(body, &wrapped); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	if wrapped.Items == nil {
		wrapped.Items = []T{}
	}
	return wrapped.Items, nil
}
