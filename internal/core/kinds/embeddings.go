package kinds

import "encoding/json"

type DiffractLLMEmbeddingRequest struct {
	Model string          `json:"model"`
	Raw   json.RawMessage `json:"-"`
}

type DiffractLLMEmbeddingResponse struct {
	Usage *Usage
	Raw   json.RawMessage
}
