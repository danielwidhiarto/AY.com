package model

import "time"

type Community struct {
	ID          int64
	Name        string
	Description string
	IconURL     string
	BannerURL   string
	Rules       string
	CreatorID   int64
	IsApproved  bool
	CreatedAt   time.Time
	Categories  []string // ✅ Tambahkan ini
}

type CreateCommunityInput struct {
	Name        string
	Description string
	LogoURL     string
	BannerURL   string
	Rules       string
	Categories  []string
	CreatorID   int64
}

type JoinRequest struct {
	UserID   int64
	Name     string
	Username string
}

type Member struct {
	CommunityID int64 // <-- boleh tetap ada
	UserID      int64
	Role        string
	JoinedAt    time.Time
	// Name, Username, ProfilePicture: dihapus atau biarin kosong
}

type Category struct {
	ID   int64
	Name string
}
