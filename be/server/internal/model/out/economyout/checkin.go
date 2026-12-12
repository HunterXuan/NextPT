package economyout

type DailyCheckinPick struct {
	TmdbId       string  `json:"tmdbId"`
	TmdbType     string  `json:"tmdbType"`
	Title        string  `json:"title"`
	Year         string  `json:"year"`
	Overview     string  `json:"overview"`
	PosterUrl    string  `json:"posterUrl"`
	Rating       float64 `json:"rating"`
	TorrentCount int     `json:"torrentCount"`
}

type DailyCheckinStatusOut struct {
	Enabled      bool              `json:"enabled"`
	CheckedIn    bool              `json:"checkedIn"`
	Date         string            `json:"date"`
	StreakDays   int               `json:"streakDays"`
	TotalDays    int               `json:"totalDays"`
	TodayReward  float64           `json:"todayReward"`
	BalanceAfter *float64          `json:"balanceAfter,omitempty"`
	DailyPick    *DailyCheckinPick `json:"dailyPick,omitempty"`
}
