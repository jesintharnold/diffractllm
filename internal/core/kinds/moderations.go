package kinds

import "encoding/json"

type DiffractLLMModerationRequest struct {
	Model string          `json:"model"`
	Raw   json.RawMessage `json:"-"`
}

type DiffractLLMModerationResponse struct {
	Raw json.RawMessage
}
