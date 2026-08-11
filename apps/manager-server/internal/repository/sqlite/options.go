package sqlite

import "time"

const (
	// SQLite permits only one writer. Keeping a single shared connection makes
	// database/sql queue background rollups and collector writes in-process
	// instead of letting them race until busy_timeout returns SQLITE_BUSY.
	defaultMaxOpenConns    = 1
	defaultMaxIdleConns    = 1
	defaultConnMaxIdleTime = 5 * time.Minute
)

type Options struct {
	Path            string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxIdleTime time.Duration
}

func (o Options) maxOpenConns() int {
	if o.MaxOpenConns > 0 {
		return o.MaxOpenConns
	}
	return defaultMaxOpenConns
}

func (o Options) maxIdleConns() int {
	if o.MaxIdleConns > 0 {
		return o.MaxIdleConns
	}
	return defaultMaxIdleConns
}

func (o Options) connMaxIdleTime() time.Duration {
	if o.ConnMaxIdleTime > 0 {
		return o.ConnMaxIdleTime
	}
	return defaultConnMaxIdleTime
}
