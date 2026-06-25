package types

import "github.com/google/uuid"

type Persistent interface {
	GetType() string
	GetId() uuid.UUID
}
