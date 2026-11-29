package catalog

import (
	"encoding/json"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// The structured price fields decode leniently: a shape the feed did not use before drops that one
// field, never the whole entry (an entry with a dropped field still keeps every other price).

// StringList is a list of strings that also accepts a single string.
type StringList []string

func (l *StringList) UnmarshalJSON(b []byte) error {
	var list []string
	if json.Unmarshal(b, &list) == nil {
		*l = list
		return nil
	}
	var one string
	if json.Unmarshal(b, &one) == nil && one != "" {
		*l = StringList{one}
	}
	return nil
}

// PriceTier is one band of tiered_pricing: the rates apply while the request's tokens (or search
// results) fall inside Range.
type PriceTier struct {
	Range                       []float64 `json:"range,omitempty"`
	MaxResultsRange             []float64 `json:"max_results_range,omitempty"`
	InputCostPerToken           *float64  `json:"input_cost_per_token,omitempty"`
	OutputCostPerToken          *float64  `json:"output_cost_per_token,omitempty"`
	CacheReadInputTokenCost     *float64  `json:"cache_read_input_token_cost,omitempty"`
	OutputCostPerReasoningToken *float64  `json:"output_cost_per_reasoning_token,omitempty"`
	InputCostPerQuery           *float64  `json:"input_cost_per_query,omitempty"`
}

type PriceTiers []PriceTier

func (t *PriceTiers) UnmarshalJSON(b []byte) error {
	var tiers []PriceTier
	if json.Unmarshal(b, &tiers) == nil {
		*t = tiers
	}
	return nil
}

// tierFor returns the band whose token range holds tokens: [low, high), and the last band is open above.
func (t PriceTiers) tierFor(tokens int64) *PriceTier {
	for i := range t {
		r := t[i].Range
		if len(r) != 2 {
			continue
		}
		if float64(tokens) >= r[0] && (float64(tokens) < r[1] || i == len(t)-1) {
			return &t[i]
		}
	}
	return nil
}

// FreeRequests is a free allowance before per-request search pricing starts.
type FreeRequests struct {
	Count       int64  `json:"count,omitempty"`
	Period      string `json:"period,omitempty"`
	SharedGroup string `json:"shared_group,omitempty"`
}

func (f *FreeRequests) UnmarshalJSON(b []byte) error {
	type plain FreeRequests
	var v plain
	if json.Unmarshal(b, &v) == nil {
		*f = FreeRequests(v)
	}
	return nil
}

// VideoClipPrices maps a clip length ("5s") to a price per resolution ("720p").
type VideoClipPrices map[string]map[string]float64

func (v *VideoClipPrices) UnmarshalJSON(b []byte) error {
	var m map[string]map[string]float64
	if json.Unmarshal(b, &m) == nil {
		*v = m
	}
	return nil
}

// price picks the shortest clip length that covers seconds, at the given resolution.
func (v VideoClipPrices) price(resolution string, seconds float64) (float64, bool) {
	type clip struct {
		seconds float64
		prices  map[string]float64
	}
	var clips []clip
	for length, prices := range v {
		s, err := strconv.ParseFloat(strings.TrimSuffix(length, "s"), 64)
		if err == nil {
			clips = append(clips, clip{s, prices})
		}
	}
	sort.Slice(clips, func(i, j int) bool { return clips[i].seconds < clips[j].seconds })
	for _, c := range clips {
		if seconds <= c.seconds {
			p, ok := c.prices[resolution]
			return p, ok
		}
	}
	return 0, false
}

// UnitCosts maps a billing unit name to its price (guardrail policy units).
type UnitCosts map[string]float64

func (u *UnitCosts) UnmarshalJSON(b []byte) error {
	var m map[string]float64
	if json.Unmarshal(b, &m) == nil {
		*u = m
	}
	return nil
}

// OffPeakPricing holds rates that apply inside the UTC windows. Captured; applied once requests are
// billed by time of day.
type OffPeakPricing struct {
	InputCostPerToken       *float64        `json:"input_cost_per_token,omitempty"`
	OutputCostPerToken      *float64        `json:"output_cost_per_token,omitempty"`
	CacheReadInputTokenCost *float64        `json:"cache_read_input_token_cost,omitempty"`
	Windows                 []OffPeakWindow `json:"windows,omitempty"`
}

type OffPeakWindow struct {
	HoursUTC StringList `json:"hours_utc,omitempty"` // the feed sends a list or one string
	Weekdays []int      `json:"weekdays,omitempty"`
}

func (o *OffPeakPricing) UnmarshalJSON(b []byte) error {
	type plain OffPeakPricing
	var v plain
	if json.Unmarshal(b, &v) == nil {
		*o = OffPeakPricing(v)
	}
	return nil
}

// ImagePrice is one cell of an image model's price grid: the rate for an image of at least MinPixels
// (as Bifrost reads these keys), at Quality (empty = any) and Steps (empty = any).
type ImagePrice struct {
	MinPixels int64   `json:"min_pixels"`
	Quality   string  `json:"quality,omitempty"`
	Steps     string  `json:"steps,omitempty"`
	Cost      float64 `json:"cost"`
}

var (
	imageGridKey      = regexp.MustCompile(`^output_cost_per_image_above_(\d+|max)_and_(\d+|max)_pixels(?:_([a-z]+)_quality|_(\d+|max)_steps)?$`)
	imageMegapixelKey = regexp.MustCompile(`^output_cost_per_image_above_(\d+)_megapixels$`)
)

// maxSide stands for "max" in a grid key: larger than any real image.
const maxSide = 1 << 20

// parseImagePriceGrid reads the grid keys of one feed entry. The plain square bands (1024, 2048, 4096
// with no quality or steps) stay on their typed Pricing fields and their strictly-above rule, so no
// price that worked before changes.
func parseImagePriceGrid(fields map[string]json.RawMessage) []ImagePrice {
	var grid []ImagePrice
	for key, raw := range fields {
		var cost float64
		if json.Unmarshal(raw, &cost) != nil {
			continue
		}
		if m := imageGridKey.FindStringSubmatch(key); m != nil {
			if m[3] == "" && m[4] == "" && m[1] == m[2] && (m[1] == "1024" || m[1] == "2048" || m[1] == "4096") {
				continue // a typed field
			}
			w, h := side(m[1]), side(m[2])
			grid = append(grid, ImagePrice{MinPixels: w * h, Quality: m[3], Steps: m[4], Cost: cost})
			continue
		}
		if m := imageMegapixelKey.FindStringSubmatch(key); m != nil {
			mp, _ := strconv.ParseInt(m[1], 10, 64)
			grid = append(grid, ImagePrice{MinPixels: mp * 1_000_000, Cost: cost})
		}
	}
	sort.Slice(grid, func(i, j int) bool {
		if grid[i].MinPixels != grid[j].MinPixels {
			return grid[i].MinPixels > grid[j].MinPixels
		}
		if grid[i].Quality != grid[j].Quality {
			return grid[i].Quality < grid[j].Quality
		}
		return grid[i].Steps < grid[j].Steps
	})
	return grid
}

func side(s string) int64 {
	if s == "max" {
		return maxSide
	}
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}

// gridRate returns the cell for an image: the largest band the image reaches, and inside that band
// the most specific match (quality and steps beat quality, which beats steps, which beats neither).
func gridRate(grid []ImagePrice, quality, steps string, pixels int64) (float64, bool) {
	if pixels <= 0 {
		return 0, false
	}
	best, bestBand, bestScore := 0.0, int64(-1), -1
	for _, cell := range grid {
		if pixels < cell.MinPixels {
			continue
		}
		if (cell.Quality != "" && cell.Quality != quality) || (cell.Steps != "" && cell.Steps != steps) {
			continue
		}
		score := 0
		if cell.Quality != "" {
			score += 2
		}
		if cell.Steps != "" {
			score++
		}
		if cell.MinPixels > bestBand || (cell.MinPixels == bestBand && score > bestScore) {
			best, bestBand, bestScore = cell.Cost, cell.MinPixels, score
		}
	}
	return best, bestBand >= 0
}

// without returns the tiers with each rate the override sets removed, so a flat override applies at every
// token count instead of losing to the base row's tiers (the rate functions read tiers before the flat rate).
// The base slice is shared by the snapshot, so it is copied, never changed.
func (t PriceTiers) without(override Pricing) PriceTiers {
	in := override.InputCostPerToken != nil
	out := override.OutputCostPerToken != nil
	read := override.CacheReadInputTokenCost != nil || override.InputCostPerTokenCacheHit != nil
	if len(t) == 0 || (!in && !out && !read) {
		return t
	}
	tiers := slices.Clone(t)
	for i := range tiers {
		if in {
			tiers[i].InputCostPerToken = nil
		}
		if out {
			tiers[i].OutputCostPerToken = nil
		}
		if read {
			tiers[i].CacheReadInputTokenCost = nil
		}
	}
	return tiers
}
