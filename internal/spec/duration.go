package spec

import (
	"fmt"
	"time"
)

// ValidateExpanded checks duration bounds after variable expansion.
func (d *DurationAssert) ValidateExpanded() error {
	values := map[string]string{"lt": d.LT, "lte": d.LTE, "gt": d.GT, "gte": d.GTE}
	parsed := map[string]time.Duration{}
	for _, key := range []string{"lt", "lte", "gt", "gte"} {
		value := values[key]
		if value == "" && d.Authored[key] == "" {
			continue
		}
		n, err := time.ParseDuration(value)
		if err != nil || n < 0 {
			return fmt.Errorf("%sassert.duration.%s: expanded value %q must be a non-negative Go duration", d.sourcePrefix(key), key, value)
		}
		parsed[key] = n
	}
	upper, up := parsed["lt"]
	if n, ok := parsed["lte"]; ok {
		upper, up = n, true
	}
	lower, low := parsed["gt"]
	if n, ok := parsed["gte"]; ok {
		lower, low = n, true
	}
	if up && low && (lower > upper || (lower == upper && (d.LT != "" || d.GT != ""))) {
		key := "lt"
		if d.LTE != "" {
			key = "lte"
		}
		return fmt.Errorf("%sassert.duration: expanded bounds form an empty interval (lower %s, upper %s)", d.sourcePrefix(key), lower, upper)
	}
	return nil
}

func (d *DurationAssert) sourcePrefix(key string) string {
	if source := d.Sources[key]; source != "" {
		return source + ": "
	}
	return ""
}

func walkDurationStrings(d *DurationAssert, visit func(string) string) *DurationAssert {
	if d == nil {
		return nil
	}
	c := *d
	c.Authored = map[string]string{}
	for key, value := range map[string]*string{"lt": &c.LT, "lte": &c.LTE, "gt": &c.GT, "gte": &c.GTE} {
		if *value != "" {
			c.Authored[key] = *value
			*value = visit(*value)
		}
	}
	return &c
}
