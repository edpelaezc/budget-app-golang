package storage

// DB is a stub for the Postgres database connection
type DB struct {
    // This will eventually hold *gorm.DB or similar
}

func New() *DB {
    return &DB{}
}
