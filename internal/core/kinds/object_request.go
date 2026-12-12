package kinds

// DiffractLLMObjectRequest is a call on a stored object: the path parameters name it.
type DiffractLLMObjectRequest struct {
	PathParams         map[string]string // as the client sent them
	UpstreamPathParams map[string]string // the provider's ids, sealed ones opened
	RawQuery           string            // forwarded as sent
}
