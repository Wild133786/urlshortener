package domain

import "errors"

var (
	ErrUrlNotFound    = errors.New("url not found")
	ErrInvalidURL     = errors.New("invalid url")
	ErrInvalidAlias   = errors.New("invalid alias")
	ErrAliasCollision = errors.New("alias collision")
	ErrMaxRetry       = errors.New("failed to generate unique alias")
)
