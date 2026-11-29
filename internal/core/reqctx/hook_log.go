package reqctx

import (
	"time"
)

type HookStatus uint8

const (
	HookOK HookStatus = iota
	HookRejected
	HookFailed
)

func (hs HookStatus) String() string {
	switch hs {
	case HookOK:
		return "ok"
	case HookRejected:
		return "rejected"
	case HookFailed:
		return "failed"
	default:
		return "unknown"
	}
}

const MaxHooks = 5

type HookResult struct {
	Name     string
	Status   HookStatus
	Duration time.Duration
	Error    string
}

type HookLog struct {
	PreCallResults      [MaxHooks]HookResult
	PreProviderResults  [MaxHooks]HookResult
	PostProviderResults [MaxHooks]HookResult
	PostCallResults     [MaxHooks]HookResult

	PreCallCount      int
	PreProviderCount  int
	PostProviderCount int
	PostCallCount     int

	PreCallTotal      time.Duration
	PreProviderTotal  time.Duration
	PostProviderTotal time.Duration
	PostCallTotal     time.Duration
}

func (hl *HookLog) reset() {
	hl.PreCallCount = 0
	hl.PreProviderCount = 0
	hl.PostProviderCount = 0
	hl.PostCallCount = 0
	hl.PreCallTotal = 0
	hl.PreProviderTotal = 0
	hl.PostProviderTotal = 0
	hl.PostCallTotal = 0
}
