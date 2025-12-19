package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"community-service/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CommunityRepository interface {
	InsertCommunity(ctx context.Context, c *model.Community) (int64, error)
	InsertCommunityCategories(ctx context.Context, communityID int64, categories []string) error
	ApproveCommunity(ctx context.Context, communityID int64) error
	RejectCommunity(ctx context.Context, communityID int64, reason string) error

	InsertJoinRequest(ctx context.Context, userID, communityID int64) error
	AcceptJoinRequest(ctx context.Context, userID, communityID int64) error
	RejectJoinRequest(ctx context.Context, userID, communityID int64) error

	PromoteToModerator(ctx context.Context, userID, communityID int64) error
	DemoteModerator(ctx context.Context, userID, communityID int64) error
	// Ubah signature
	GetCommunityMembers(ctx context.Context, communityID int64) ([]*model.Member, error)

	GetUserCommunities(ctx context.Context, userID int64) ([]*model.Community, error)
	GetAvailableCommunities(ctx context.Context, offset, limit int32) ([]*model.Community, error)
	GetCommunityDetail(ctx context.Context, communityID int64) (*model.Community, []string, error)
	SearchCommunities(ctx context.Context, query string, categories []string, offset, limit int32) ([]*model.Community, error)
	GetPendingCommunities(ctx context.Context) ([]*model.Community, error)
	InsertCommunityMember(ctx context.Context, m *model.Member) error

	GetPendingCommunitiesForUser(ctx context.Context, userID int64) ([]*model.Community, error)
	GetJoinRequestUserIDs(ctx context.Context, communityID int64) ([]int64, error)
}

type communityRepo struct {
	db *pgxpool.Pool
}

func NewCommunityRepo(db *pgxpool.Pool) CommunityRepository {
	return &communityRepo{db: db}
}

func (r *communityRepo) InsertCommunity(ctx context.Context, c *model.Community) (int64, error) {
	query := `
		INSERT INTO communities (name, description, icon_url, banner_url, rules, creator_id, is_approved, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id;
	`
	var id int64
	err := r.db.QueryRow(ctx, query,
		c.Name, c.Description, c.IconURL, c.BannerURL,
		c.Rules, c.CreatorID, c.IsApproved, c.CreatedAt,
	).Scan(&id)
	return id, err
}

func (r *communityRepo) InsertCommunityCategories(ctx context.Context, communityID int64, categories []string) error {
	batch := &pgx.Batch{}
	for _, cat := range categories {
		batch.Queue(`
            INSERT INTO community_categories (community_id, category)
            VALUES ($1, $2)
        `, communityID, cat)
	}
	br := r.db.SendBatch(ctx, batch)
	return br.Close()
}

func (r *communityRepo) ApproveCommunity(ctx context.Context, communityID int64) error {
	_, err := r.db.Exec(ctx, `UPDATE communities SET is_approved = true WHERE id = $1`, communityID)
	return err
}

func (r *communityRepo) RejectCommunity(ctx context.Context, communityID int64, reason string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM communities WHERE id = $1`, communityID)
	return err
}

func (r *communityRepo) InsertJoinRequest(ctx context.Context, userID, communityID int64) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO join_requests (user_id, community_id, requested_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, community_id) DO NOTHING`,
		userID, communityID, time.Now())
	return err
}

func (r *communityRepo) GetJoinRequestUserIDs(ctx context.Context, communityID int64) ([]int64, error) {
	rows, err := r.db.Query(ctx, `
		SELECT user_id FROM join_requests WHERE community_id = $1
	`, communityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var uid int64
		if err := rows.Scan(&uid); err != nil {
			return nil, err
		}
		ids = append(ids, uid)
	}
	return ids, nil
}

func (r *communityRepo) AcceptJoinRequest(ctx context.Context, userID, communityID int64) error {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// default role = member
	_, err = tx.Exec(ctx,
		`INSERT INTO community_members (user_id, community_id, role, joined_at)
        VALUES ($1, $2, 'member', NOW()) ON CONFLICT DO NOTHING`, userID, communityID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx,
		`DELETE FROM join_requests WHERE user_id = $1 AND community_id = $2`, userID, communityID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *communityRepo) RejectJoinRequest(ctx context.Context, userID, communityID int64) error {
	_, err := r.db.Exec(ctx,
		`DELETE FROM join_requests WHERE user_id = $1 AND community_id = $2`, userID, communityID)
	return err
}

func (r *communityRepo) PromoteToModerator(ctx context.Context, userID, communityID int64) error {
	_, err := r.db.Exec(ctx,
		`UPDATE community_members SET role = 'moderator' WHERE user_id = $1 AND community_id = $2`,
		userID, communityID)
	return err
}
func (r *communityRepo) DemoteModerator(ctx context.Context, userID, communityID int64) error {
	_, err := r.db.Exec(ctx,
		`UPDATE community_members SET role = 'member' WHERE user_id = $1 AND community_id = $2`,
		userID, communityID)
	return err
}

func (r *communityRepo) GetCommunityMembers(ctx context.Context, communityID int64) ([]*model.Member, error) {
	rows, err := r.db.Query(ctx, `
        SELECT user_id, role, joined_at
        FROM community_members
        WHERE community_id = $1`, communityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []*model.Member
	for rows.Next() {
		var m model.Member
		var joinedAt time.Time
		if err := rows.Scan(&m.UserID, &m.Role, &joinedAt); err != nil {
			return nil, err
		}
		m.JoinedAt = joinedAt
		members = append(members, &m)
	}
	return members, nil
}

func (r *communityRepo) GetUserCommunities(ctx context.Context, userID int64) ([]*model.Community, error) {
	rows, err := r.db.Query(ctx, `
		SELECT c.id, c.name, c.description, c.icon_url, c.banner_url, c.rules, c.creator_id, c.is_approved, c.created_at
		FROM communities c
		JOIN community_members cm ON cm.community_id = c.id
		WHERE cm.user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCommunities(rows)
}

func (r *communityRepo) GetAvailableCommunities(ctx context.Context, offset, limit int32) ([]*model.Community, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, description, icon_url, banner_url, rules, creator_id, is_approved, created_at
		FROM communities
		WHERE is_approved = true
		ORDER BY created_at DESC
		OFFSET $1 LIMIT $2`, offset, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCommunities(rows)
}

func (r *communityRepo) GetPendingCommunitiesForUser(ctx context.Context, userID int64) ([]*model.Community, error) {
	rows, err := r.db.Query(ctx, `
        SELECT c.id, c.name, c.description, c.icon_url, c.banner_url, c.rules, c.creator_id, c.is_approved, c.created_at
        FROM join_requests jr
        JOIN communities c ON c.id = jr.community_id
        WHERE jr.user_id = $1
    `, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCommunities(rows)
}

func (r *communityRepo) GetPendingCommunities(ctx context.Context) ([]*model.Community, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, description, icon_url, banner_url, rules, creator_id, is_approved, created_at
		FROM communities
		WHERE is_approved = false`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*model.Community
	for rows.Next() {
		var c model.Community
		if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.IconURL, &c.BannerURL, &c.Rules, &c.CreatorID, &c.IsApproved, &c.CreatedAt); err != nil {
			return nil, err
		}

		cats, err := r.getCategoriesForCommunity(ctx, c.ID)
		if err != nil {
			return nil, err
		}
		c.Categories = cats

		result = append(result, &c)
	}
	return result, nil
}
func (r *communityRepo) InsertCommunityMember(ctx context.Context, m *model.Member) error {
	_, err := r.db.Exec(ctx, `
        INSERT INTO community_members (user_id, community_id, role, joined_at)
        VALUES ($1, $2, $3, $4)
        ON CONFLICT DO NOTHING
    `, m.UserID, m.CommunityID, m.Role, m.JoinedAt)
	return err
}

func (r *communityRepo) getCategoriesForCommunity(ctx context.Context, communityID int64) ([]string, error) {
	rows, err := r.db.Query(ctx, `
		SELECT category
		FROM community_categories
		WHERE community_id = $1`, communityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		result = append(result, name)
	}
	return result, nil
}

func (r *communityRepo) GetCommunityDetail(ctx context.Context, communityID int64) (*model.Community, []string, error) {
	var c model.Community
	err := r.db.QueryRow(ctx, `
		SELECT id, name, description, icon_url, banner_url, rules, creator_id, is_approved, created_at
		FROM communities WHERE id = $1`, communityID).
		Scan(&c.ID, &c.Name, &c.Description, &c.IconURL, &c.BannerURL, &c.Rules, &c.CreatorID, &c.IsApproved, &c.CreatedAt)
	if err != nil {
		return nil, nil, err
	}

	cats, err := r.getCategoriesForCommunity(ctx, communityID)
	if err != nil {
		return nil, nil, err
	}

	return &c, cats, nil
}

func (r *communityRepo) SearchCommunities(ctx context.Context, query string, categories []string, offset, limit int32) ([]*model.Community, error) {
	q := `
		SELECT DISTINCT c.id, c.name, c.description, c.icon_url, c.banner_url, c.rules, c.creator_id, c.is_approved, c.created_at
		FROM communities c
		LEFT JOIN community_categories cc ON cc.community_id = c.id
		JOIN community_category_master m ON cc.category_id = m.id
		WHERE c.is_approved = true AND (LOWER(c.name) LIKE $1 OR LOWER(c.description) LIKE $1)`
	args := []interface{}{fmt.Sprintf("%%%s%%", strings.ToLower(query))}

	if len(categories) > 0 {
		q += ` AND m.name = ANY($2)`
		args = append(args, categories)
	}

	q += ` ORDER BY c.created_at DESC OFFSET $3 LIMIT $4`
	args = append(args, offset, limit)

	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCommunities(rows)
}

func scanCommunities(rows pgx.Rows) ([]*model.Community, error) {
	var result []*model.Community
	for rows.Next() {
		var c model.Community
		if err := rows.Scan(
			&c.ID, &c.Name, &c.Description, &c.IconURL, &c.BannerURL,
			&c.Rules, &c.CreatorID, &c.IsApproved, &c.CreatedAt,
		); err != nil {
			return nil, err
		}
		result = append(result, &c)
	}
	return result, nil
}
