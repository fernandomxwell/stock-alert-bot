package ports

// WatchlistRepository defines persistence operations for user watchlists.
type WatchlistRepository interface {
	Add(userID int64, ticker string) error
	Remove(userID int64, ticker string) error
	GetByUser(userID int64) ([]string, error)
	GetAllUsers() (map[int64][]string, error)
}
