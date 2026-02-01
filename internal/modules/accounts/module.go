package accounts

import "budget-app-golang/internal/platform/storage"

type Module struct {
    db *storage.DB
}

func New(db *storage.DB) *Module {
    return &Module{
        db: db,
    }
}

// Ensure Module implements ModuleAPI (compile-time check)
// This is commented out for now because implementation is empty/stubbed
// var _ ModuleAPI = (*Module)(nil)
