package configenv

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type ConfigReader struct {
	errs   []error
	reader func(string) string
}

func NewConfigReader(reader func(string) string) *ConfigReader {
	return &ConfigReader{
		errs:   make([]error, 0),
		reader: reader,
	}
}

func (r *ConfigReader) String(key, defaultValue string) string {
	value := r.reader(key)
	if value != "" {
		return value
	}
	return defaultValue
}

func (r *ConfigReader) Int(key string, defaultValue int) int {
	value := r.reader(key)

	intValue, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return defaultValue
	}
	return intValue
}

func (r *ConfigReader) Bool(key string, defaultValue bool) bool {
	value := r.reader(key)
	switch strings.ToLower(value) {
	case "false":
		return false
	case "true":
		return true
	default:
		return defaultValue
	}
}

func (r *ConfigReader) Required(key string) string {
	value := strings.TrimSpace(r.reader(key))
	if value == "" {
		r.errs = append(r.errs, fmt.Errorf("%s is required", key))
		return ""
	}
	return value
}

func (r *ConfigReader) Err() error {
	if len(r.errs) > 0 {
		return errors.Join(r.errs...)
	}
	return nil
}
