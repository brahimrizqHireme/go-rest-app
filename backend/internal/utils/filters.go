package utils

import (
	"net/http"
	"strconv"
	"strings"
)

type Filters map[string]string

func ParseFilters(r *http.Request) Filters {
	filters := make(Filters)
	query := r.URL.Query()

	for key, values := range query {
		if !strings.HasPrefix(key, "filters[") || !strings.HasSuffix(key, "]") {
			continue
		}

		field := strings.TrimSuffix(strings.TrimPrefix(key, "filters["), "]")
		value := strings.Trim(values[0], "'\"")

		if value != "" {
			filters[field] = value
		}
	}

	return filters
}

func (f Filters) Get(key string) (string, bool) {
	val, ok := f[key]
	return val, ok
}

func (f Filters) GetString(key string) *string {
	if val, ok := f[key]; ok {
		return &val
	}
	return nil
}

func (f Filters) GetInt(key string) *int {
	if val, ok := f[key]; ok {
		if v, err := strconv.Atoi(val); err == nil {
			return &v
		}
	}
	return nil
}

func (f Filters) GetBool(key string) *bool {
	if val, ok := f[key]; ok {
		if b, err := strconv.ParseBool(val); err == nil {
			return &b
		}
	}
	return nil
}

func (f Filters) GetFloat(key string) *float64 {
	if val, ok := f[key]; ok {
		if v, err := strconv.ParseFloat(val, 64); err == nil {
			return &v
		}
	}
	return nil
}
