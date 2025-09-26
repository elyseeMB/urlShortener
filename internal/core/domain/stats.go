package domain

import "time"

type Platform int

const (
	PlatformUnknown Platform = iota
	PlatformInstagram
	PlatformTwitter
	PlatformYoutube
)

func (p Platform) String() string {
	switch p {
	case PlatformInstagram:
		return "Instagram"
	case PlatformTwitter:
		return "Twitter"
	case PlatformYoutube:
		return "Youtube"
	default:
		return "Unknown"
	}
}

type Stats struct {
	Id        string    `json:"id"`
	Platform  Platform  `json:"platform"`
	LinkID    string    `json:"link_id"`
	CreatedAt time.Time `json:"created_at"`
}
