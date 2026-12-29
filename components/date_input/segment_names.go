package dateinput

// segmentLabels name the segments for assistive technology.
var segmentLabels = map[string]string{"day": "Day", "month": "Month", "year": "Year"}

// segmentPlaceholders are shown in empty segments.
var segmentPlaceholders = map[string]string{"day": "dd", "month": "mm", "year": "yyyy"}

// segmentMaximums are the highest values of the segments, before the
// month and year narrow the day.
var segmentMaximums = map[string]int{"day": 31, "month": 12, "year": 9999}
