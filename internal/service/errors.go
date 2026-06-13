package service

import (
	"errors"

	"github.com/AlexandrKudryavtsev/go-distributed-cache/internal/cluster"
)

type KeyOwnedByAnotherNodeError struct {
	Owner cluster.Node
}

func (e KeyOwnedByAnotherNodeError) Error() string {
	return "key owned by another node"
}

var (
	ErrOwnerNotFound      = errors.New("owner not found")
	ErrCacheItemNotFound  = errors.New("cache item not found")
	ErrCacheItemNotStored = errors.New("cache item not stored")
)
