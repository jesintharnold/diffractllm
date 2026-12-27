package metrics

import (
	"bytes"
	"strconv"
	"unicode/utf8"

	"diffractllm/internal/config"
	"diffractllm/internal/core/reqctx"
)

func (m *MetricsEngine) KeepsAnswers() bool {
	return m != nil && m.config.PayloadMode == config.PayloadModeFull
}

func (m *MetricsEngine) capturePayload(e *MetricEvent, rctx *reqctx.DiffractLLMContext) {
	switch m.config.PayloadMode {
	case config.PayloadModeFull:
	case config.PayloadModeErrorsOnly:
		if e.Outcome.Result == ResultOK || e.Outcome.Result == ResultClientAbort {
			return
		}
	default:
		return
	}

	limit := m.config.PayloadMaxKB << 10
	req, reqCut := clip(rctx.BodyBytes, limit)
	res, resCut := clip(rctx.ResponseBody, limit)
	if req == nil && res == nil {
		return
	}
	e.Payload = &EventPayload{ClientRequest: req, ClientResponse: res}
	e.PayloadState = PayloadReady
	if reqCut || resCut {
		e.PayloadState = PayloadTruncated
	}
}

// Over the limit, long strings lose their middle, so the body stays JSON and keeps every message.
func clip(b []byte, limit int) ([]byte, bool) {
	if len(b) == 0 {
		return nil, false
	}
	if len(b) <= limit {
		return bytes.Clone(b), false
	}
	for _, keep := range [...]int{8 << 10, 2 << 10, 512, 128} {
		if out, ok := shortenStrings(b, keep, limit); ok {
			return out, true
		}
	}
	return bytes.Clone(b[:limit]), true
}

func shortenStrings(b []byte, keep, limit int) ([]byte, bool) {
	out := make([]byte, 0, limit)
	for len(b) > 0 && len(out) <= limit {
		open := bytes.IndexByte(b, '"') + 1
		if open == 0 {
			out = append(out, b...)
			break
		}
		end := open
		for end < len(b) && b[end] != '"' {
			end = nextChar(b, end)
		}
		if end >= len(b) {
			return nil, false
		}
		if end-open > keep {
			head := open
			for head < open+keep/2 {
				head = nextChar(b, head)
			}
			tail := head
			for tail < end-keep/2 {
				tail = nextChar(b, tail)
			}
			out = append(out, b[:head]...)
			out = append(out, " ... "...)
			out = strconv.AppendInt(out, int64(tail-head), 10)
			out = append(out, " bytes cut ... "...)
			out = append(out, b[tail:end+1]...)
		} else {
			out = append(out, b[:end+1]...)
		}
		b = b[end+1:]
	}
	return out, len(out) <= limit
}

// nextChar steps over one character of a JSON string, so a cut never splits an escape or a UTF-8 character.
func nextChar(b []byte, i int) int {
	if b[i] == '\\' {
		if i+1 < len(b) && b[i+1] == 'u' {
			return i + 6
		}
		return i + 2
	}
	for i++; i < len(b) && !utf8.RuneStart(b[i]); i++ {
	}
	return i
}
