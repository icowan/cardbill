package financecore

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"time"

	"github.com/icowan/cardbill/internal/encode"
	"github.com/icowan/cardbill/internal/mingzhang/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *repository) ListBookMembers(ctx context.Context, accountID uint, bookPublicID string) ([]BookMember, error) {
	book, err := r.GetAuthorizedBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	var rows []BookMember
	err = r.db.WithContext(ctx).Table("finance_book_members AS m").
		Select("m.public_id AS id, u.public_id AS account_id, u.display_name AS name, m.role").
		Joins("JOIN finance_users AS u ON u.id = m.account_id").
		Where("m.book_id = ?", book.ID).Order("CASE m.role WHEN 'owner' THEN 0 WHEN 'editor' THEN 1 ELSE 2 END, m.created_at").Scan(&rows).Error
	return rows, err
}

func (r *repository) CreateBookInvitation(ctx context.Context, accountID uint, bookPublicID, role string) (*BookInvitation, error) {
	if role != "editor" && role != "viewer" {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "邀请角色无效")
	}
	book, err := r.getBookWithCapability(ctx, accountID, bookPublicID, "manage")
	if err != nil {
		return nil, err
	}
	rawToken := make([]byte, 32)
	if _, err := rand.Read(rawToken); err != nil {
		return nil, err
	}
	token := base64.RawURLEncoding.EncodeToString(rawToken)
	now := time.Now().UTC()
	invitation := model.FinanceBookInvitation{PublicID: newPublicID(), BookID: book.ID, TokenHash: identityHash(token), Role: role, Status: "active", ExpiresAt: now.Add(7 * 24 * time.Hour), CreatedAt: now}
	if err := r.db.WithContext(ctx).Create(&invitation).Error; err != nil {
		return nil, err
	}
	return &BookInvitation{ID: invitation.PublicID, BookID: book.PublicID, Role: invitation.Role, Token: token, ExpiresAt: invitation.ExpiresAt}, nil
}

func (r *repository) PreviewInvitation(ctx context.Context, accountID uint, token string) (*InvitationPreview, error) {
	if token == "" {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "邀请令牌不能为空")
	}
	var row struct {
		BookID    string
		BookName  string
		Role      string
		ExpiresAt time.Time
		Status    string
	}
	err := r.db.WithContext(ctx).Table("finance_book_invitations AS i").
		Select("b.public_id AS book_id, b.name AS book_name, i.role, i.expires_at, i.status").
		Joins("JOIN finance_books AS b ON b.id = i.book_id").
		Where("i.token_hash = ?", identityHash(token)).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, encode.NewFinanceError(encode.FinanceNotFound, "邀请不存在")
	}
	if err != nil {
		return nil, err
	}
	if row.Status != "active" || !row.ExpiresAt.After(time.Now().UTC()) {
		return nil, encode.NewFinanceError(encode.FinanceConflict, "邀请已失效")
	}
	return &InvitationPreview{BookID: row.BookID, BookName: row.BookName, Role: row.Role, ExpiresAt: row.ExpiresAt}, nil
}

func (r *repository) AcceptInvitation(ctx context.Context, accountID uint, token string) (*model.FinanceBook, error) {
	if token == "" {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "邀请令牌不能为空")
	}
	var result *model.FinanceBook
	err := r.WithinTransaction(ctx, func(repo Repository) error {
		rr := repo.(*repository)
		var invitation model.FinanceBookInvitation
		if err := rr.db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("token_hash = ?", identityHash(token)).First(&invitation).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return encode.NewFinanceError(encode.FinanceNotFound, "邀请不存在")
		} else if err != nil {
			return err
		}
		now := time.Now().UTC()
		if invitation.Status != "active" {
			if invitation.Status == "accepted" && invitation.AcceptedBy != nil && *invitation.AcceptedBy == accountID {
				return rr.loadAcceptedBook(ctx, accountID, invitation.BookID, &result)
			}
			return encode.NewFinanceError(encode.FinanceConflict, "邀请已使用或失效")
		}
		if !invitation.ExpiresAt.After(now) {
			_ = rr.db.Model(&invitation).Updates(map[string]any{"status": "expired"}).Error
			return encode.NewFinanceError(encode.FinanceConflict, "邀请已过期")
		}
		var membership model.FinanceBookMember
		membershipErr := rr.db.Where("book_id=? AND account_id=?", invitation.BookID, accountID).First(&membership).Error
		if membershipErr != nil && !errors.Is(membershipErr, gorm.ErrRecordNotFound) {
			return membershipErr
		}
		if errors.Is(membershipErr, gorm.ErrRecordNotFound) {
			membership = model.FinanceBookMember{PublicID: newPublicID(), BookID: invitation.BookID, AccountID: accountID, Role: invitation.Role, CreatedAt: now, UpdatedAt: now}
			if err := rr.db.Create(&membership).Error; err != nil {
				return err
			}
		}
		if err := rr.db.Model(&invitation).Updates(map[string]any{"status": "accepted", "accepted_by": accountID, "accepted_at": now}).Error; err != nil {
			return err
		}
		var user model.FinanceUser
		if err := rr.db.First(&user, accountID).Error; err != nil {
			return err
		}
		var ownerCount int64
		if err := rr.db.Model(&model.FinanceBook{}).Where("owner_account_id = ?", accountID).Count(&ownerCount).Error; err != nil {
			return err
		}
		if ownerCount == 0 && user.Status == "onboarding" {
			if err := rr.db.Model(&user).Updates(map[string]any{"status": "active", "updated_at": now}).Error; err != nil {
				return err
			}
			if err := rr.db.Model(&model.FinanceUserProfile{}).Where("account_id = ?", accountID).Updates(map[string]any{"onboarding_path": "invited_member", "onboarding_completed_at": now, "updated_at": now}).Error; err != nil {
				return err
			}
		}
		return rr.loadAcceptedBook(ctx, accountID, invitation.BookID, &result)
	})
	return result, err
}

func (r *repository) loadAcceptedBook(ctx context.Context, accountID uint, bookID uint, result **model.FinanceBook) error {
	var book model.FinanceBook
	if err := r.db.WithContext(ctx).Select("finance_books.*, finance_book_members.role AS role").Joins("JOIN finance_book_members ON finance_book_members.book_id=finance_books.id AND finance_book_members.account_id=?", accountID).Where("finance_books.id=?", bookID).First(&book).Error; err != nil {
		return err
	}
	*result = &book
	return nil
}

func (r *repository) UpdateBookMemberRole(ctx context.Context, accountID uint, bookPublicID, memberPublicID, role string) error {
	if role != "editor" && role != "viewer" {
		return encode.NewFinanceError(encode.FinanceValidation, "成员角色无效")
	}
	book, err := r.getBookWithCapability(ctx, accountID, bookPublicID, "manage")
	if err != nil {
		return err
	}
	var member model.FinanceBookMember
	if err := r.db.WithContext(ctx).Where("book_id=? AND public_id=?", book.ID, memberPublicID).First(&member).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return notFound("成员不存在")
	} else if err != nil {
		return err
	}
	if member.Role == "owner" {
		return conflict("所有者角色不能修改")
	}
	result := r.db.WithContext(ctx).Model(&model.FinanceBookMember{}).Where("book_id=? AND public_id=? AND role <> 'owner'", book.ID, memberPublicID).Updates(map[string]any{"role": role, "updated_at": time.Now().UTC()})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return notFound("成员不存在或不可修改")
	}
	return nil
}

func (r *repository) RemoveBookMember(ctx context.Context, accountID uint, bookPublicID, memberPublicID string) error {
	book, err := r.getBookWithCapability(ctx, accountID, bookPublicID, "manage")
	if err != nil {
		return err
	}
	var member model.FinanceBookMember
	if err := r.db.WithContext(ctx).Where("book_id=? AND public_id=?", book.ID, memberPublicID).First(&member).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	} else if err != nil {
		return err
	}
	if member.Role == "owner" {
		return conflict("所有者不能被移除")
	}
	result := r.db.WithContext(ctx).Where("book_id=? AND public_id=? AND role <> 'owner'", book.ID, memberPublicID).Delete(&model.FinanceBookMember{})
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (r *repository) TransferBookOwnership(ctx context.Context, accountID uint, bookPublicID, memberPublicID string) error {
	var resultErr error
	err := r.WithinTransaction(ctx, func(repo Repository) error {
		rr := repo.(*repository)
		var book model.FinanceBook
		if err := rr.db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("public_id=?", bookPublicID).First(&book).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return notFound("账本不存在")
		} else if err != nil {
			return err
		}
		if book.OwnerAccountID != accountID {
			return encode.NewFinanceError(encode.FinanceForbidden, "只有所有者可以转移所有权")
		}
		var target model.FinanceBookMember
		if err := rr.db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("book_id=? AND public_id=?", book.ID, memberPublicID).First(&target).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return notFound("目标成员不存在")
		} else if err != nil {
			return err
		}
		if target.Role == "owner" {
			return conflict("目标成员已经是所有者")
		}
		var current model.FinanceBookMember
		if err := rr.db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("book_id=? AND role='owner'", book.ID).First(&current).Error; err != nil {
			return err
		}
		if err := rr.db.Model(&current).Updates(map[string]any{"role": "editor", "updated_at": time.Now().UTC()}).Error; err != nil {
			return err
		}
		if err := rr.db.Model(&target).Updates(map[string]any{"role": "owner", "updated_at": time.Now().UTC()}).Error; err != nil {
			return err
		}
		resultErr = rr.db.Model(&model.FinanceBook{}).Where("id=? AND owner_account_id=?", book.ID, accountID).Updates(map[string]any{"owner_account_id": target.AccountID, "version": gorm.Expr("version + 1"), "updated_at": time.Now().UTC()}).Error
		return resultErr
	})
	return err
}

func (r *repository) LeaveBook(ctx context.Context, accountID uint, bookPublicID string) error {
	book, err := r.GetAuthorizedBook(ctx, accountID, bookPublicID)
	if err != nil {
		return err
	}
	if book.Role == "owner" {
		return conflict("所有者必须先转移所有权")
	}
	return r.db.WithContext(ctx).Where("book_id=? AND account_id=?", book.ID, accountID).Delete(&model.FinanceBookMember{}).Error
}
