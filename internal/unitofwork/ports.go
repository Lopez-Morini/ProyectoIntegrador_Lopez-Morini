// Package unitofwork define los puertos de persistencia administrativa compartidos.
// Los repositorios entregados al callback solo son válidos durante esa transacción.
package unitofwork

import "context"

type Identity interface {
	CreateUser(ctx context.Context, id, role string, at int64) error
}

type Access interface {
	CreateSession(ctx context.Context, id, userID string, at int64) error
}

type Inventory interface {
	CreateRobot(ctx context.Context, id, modelID string, at int64) error
}

type Assignments interface {
	AssignRobot(ctx context.Context, userID, robotID string, at int64) error
}

type Audit interface {
	RecordAuditEvent(ctx context.Context, id, actorID, event string, at int64) error
}

type Repositories struct {
	Identity    Identity
	Access      Access
	Inventory   Inventory
	Assignments Assignments
	Audit       Audit
}

type Transactions interface {
	Within(context.Context, func(Repositories) error) error
}
