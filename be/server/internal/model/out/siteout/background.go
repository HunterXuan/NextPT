package siteout

type BackgroundGetOut struct {
	Enabled        bool   `json:"enabled"`
	Image          string `json:"image"`
	DarkImage      string `json:"darkImage"`
	DefaultSurface string `json:"defaultSurface"`
}
