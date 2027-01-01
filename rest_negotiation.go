package gomix

import (
	"mime"
	"strconv"
	"strings"
)

// acceptedRange is a media range of an Accept header, such as text/* or
// application/json;q=0.5, and how much the client wants it.
type acceptedRange struct {
	kind, subkind string
	quality       float64
}

// acceptedRanges reads an Accept header. A range without a quality has
// 1; one that cannot be read is left out.
func acceptedRanges(header string) []acceptedRange {
	var ranges []acceptedRange
	for _, part := range strings.Split(header, ",") {
		mediaRange, parameters, err := mime.ParseMediaType(strings.TrimSpace(part))
		if err != nil {
			continue
		}
		kind, subkind, found := strings.Cut(mediaRange, "/")
		if !found {
			continue
		}
		quality := 1.0
		if text, given := parameters["q"]; given {
			if parsed, err := strconv.ParseFloat(text, 64); err == nil {
				quality = parsed
			}
		}
		ranges = append(ranges, acceptedRange{kind: kind, subkind: subkind, quality: quality})
	}
	return ranges
}

// qualityOf is how much the ranges want mediaType: the quality of the most
// specific range that covers it, and whether any does.
func qualityOf(ranges []acceptedRange, mediaType MediaType) (float64, bool) {
	kind, subkind, _ := strings.Cut(string(mediaType), "/")
	specificity, quality := -1, 0.0
	for _, accepted := range ranges {
		var level int
		switch {
		case accepted.kind == kind && accepted.subkind == subkind:
			level = 2
		case accepted.kind == kind && accepted.subkind == "*":
			level = 1
		case accepted.kind == "*" && accepted.subkind == "*":
			level = 0
		default:
			continue
		}
		if level > specificity {
			specificity, quality = level, accepted.quality
		}
	}
	return quality, specificity >= 0
}

// negotiate picks the format of formats the Accept header wants most, the
// first of formats when it wants them equally or says nothing, and whether
// it accepts any.
func negotiate(header string, formats []BodyFormat) (BodyFormat, bool) {
	if strings.TrimSpace(header) == "" {
		return formats[0], true
	}
	ranges := acceptedRanges(header)
	var chosen BodyFormat
	best := 0.0
	for _, format := range formats {
		if quality, covered := qualityOf(ranges, format.MediaType); covered && quality > best {
			chosen, best = format, quality
		}
	}
	return chosen, best > 0
}
