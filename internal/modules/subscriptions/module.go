package subscriptions

import "budget-app-golang/internal/platform/storage"

type Module struct {
    db *storage.DB
}

func New(db *storage.DB) *Module {
    return &Module{
        db: db,
    }
}
