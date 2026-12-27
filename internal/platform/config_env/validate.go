package configenv

import (
	"errors"
	"slices"
	"strings"
)

var envs = []string{"dev", "prod"}

func ValidateAppEnv(env string) error {
	if !slices.Contains(envs, env) {
		return errors.New("APP_ENV: value should be " + strings.Join(envs, ", "))
	}
	return nil
}
