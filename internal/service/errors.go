package service

import (
	"errors"
)

var (
	ErrOwnerNotFound      = errors.New("owner not found")
	ErrCacheItemNotFound  = errors.New("cache item not found")
	ErrCacheItemNotStored = errors.New("cache item not stored")
)
