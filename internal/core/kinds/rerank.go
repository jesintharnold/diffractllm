package kinds

import "encoding/json"

type DiffractLLMRerankRequest struct {
	Model string          `json:"model"`
	Raw   json.RawMessage `json:"-"`
}

type DiffractLLMRerankResponse struct {
	Usage *Usage
	Raw   json.RawMessage
}
