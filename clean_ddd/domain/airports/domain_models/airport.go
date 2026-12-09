package domain_models

import (
	"errors"
	"strings"
)

type Airport struct {
	name string
	code string
}

func NewAirport(name string, code string) (*Airport, error) {
	if strings.TrimSpace(name) == "" {
		return nil, errors.New("airport name is required")
	}
	if strings.TrimSpace(code) == "" {
		return nil, errors.New("airport code is required")
	}

	return &Airport{
		name: name,
		code: code,
	}, nil
}

func (a *Airport) Name() string {
	return a.name
}

func (a *Airport) Code() string {
	return a.code
}
