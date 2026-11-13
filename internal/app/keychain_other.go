//go:build !darwin

package app

import "errors"

func newTokenStore(string) (tokenStore, error) {
	return nil, errors.New("DiDa accounts require macOS Keychain")
}
