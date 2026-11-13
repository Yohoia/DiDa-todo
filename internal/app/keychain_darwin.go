//go:build darwin

package app

import (
	"errors"
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
)

// The file-based macOS Keychain supports directly distributed apps without
// requiring a Keychain Sharing entitlement. No token is passed on a command line.
type keychain struct {
	service string
	find    func(uintptr, uint32, string, uint32, string, *uint32, *unsafe.Pointer, *uintptr) int32
	free    func(unsafe.Pointer, unsafe.Pointer) int32
	add     func(uintptr, uint32, string, uint32, string, uint32, string, *uintptr) int32
	update  func(uintptr, unsafe.Pointer, uint32, string) int32
	remove  func(uintptr) int32
	release func(uintptr)
}

const (
	keychainAccount  = "session"
	keychainNotFound = -25300
)

func newTokenStore(service string) (tokenStore, error) {
	sec, err := purego.Dlopen("/System/Library/Frameworks/Security.framework/Security", purego.RTLD_LAZY|purego.RTLD_LOCAL)
	if err != nil {
		return nil, err
	}
	cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY|purego.RTLD_LOCAL)
	if err != nil {
		return nil, err
	}
	k := &keychain{service: service}
	purego.RegisterLibFunc(&k.find, sec, "SecKeychainFindGenericPassword")
	purego.RegisterLibFunc(&k.free, sec, "SecKeychainItemFreeContent")
	purego.RegisterLibFunc(&k.add, sec, "SecKeychainAddGenericPassword")
	purego.RegisterLibFunc(&k.update, sec, "SecKeychainItemModifyAttributesAndData")
	purego.RegisterLibFunc(&k.remove, sec, "SecKeychainItemDelete")
	purego.RegisterLibFunc(&k.release, cf, "CFRelease")
	return k, nil
}

func keychainError(status int32) error {
	if status == 0 {
		return nil
	}
	return fmt.Errorf("Keychain error (%d)", status)
}

func (k *keychain) item() (uintptr, int32) {
	var item uintptr
	status := k.find(0, uint32(len(k.service)), k.service, uint32(len(keychainAccount)), keychainAccount, nil, nil, &item)
	return item, status
}

func (k *keychain) read() (string, error) {
	var n uint32
	var ptr unsafe.Pointer
	status := k.find(0, uint32(len(k.service)), k.service, uint32(len(keychainAccount)), keychainAccount, &n, &ptr, nil)
	if status == keychainNotFound {
		return "", nil
	}
	if err := keychainError(status); err != nil {
		return "", err
	}
	if ptr == nil {
		return "", errors.New("empty Keychain item")
	}
	defer k.free(nil, ptr)
	return string(unsafe.Slice((*byte)(ptr), n)), nil
}

func (k *keychain) write(value string) error {
	item, status := k.item()
	if status == keychainNotFound {
		return keychainError(k.add(0, uint32(len(k.service)), k.service, uint32(len(keychainAccount)), keychainAccount, uint32(len(value)), value, nil))
	}
	if err := keychainError(status); err != nil {
		return err
	}
	defer k.release(item)
	return keychainError(k.update(item, nil, uint32(len(value)), value))
}

func (k *keychain) clear() error {
	item, status := k.item()
	if status == keychainNotFound {
		return nil
	}
	if err := keychainError(status); err != nil {
		return err
	}
	defer k.release(item)
	return keychainError(k.remove(item))
}
