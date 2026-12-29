package financecore

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/icowan/cardbill/internal/encode"
	"github.com/icowan/cardbill/internal/mingzhang/model"
	"github.com/icowan/cardbill/internal/repository/types"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RepaymentInput struct {
	SourceAccountID, IdempotencyKey string
	Version, AmountFen              int64
	OccurredAt                      time.Time
}

type RepaymentResult struct {
	model.FinanceCreditCardStatement
	CardID, TransactionID string
}

func (r *repository) RecordRepayment(ctx context.Context, accountID uint, bookPublicID, statementPublicID string, input RepaymentInput) (*RepaymentResult, error) {
	if input.AmountFen <= 0 || input.OccurredAt.IsZero() || input.Version < 0 {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "还款金额、时间或版本无效")
	}
	if input.SourceAccountID != "" || input.Version != 0 || input.IdempotencyKey != "" {
		if input.SourceAccountID == "" || input.Version <= 0 || input.IdempotencyKey == "" {
			return nil, encode.NewFinanceError(encode.FinanceValidation, "请提供付款账户、账单版本和幂等键")
		}
	}
	out := &RepaymentResult{}
	err := r.WithinTransaction(ctx, func(repo Repository) error {
		rr := repo.(*repository)
		book, err := rr.GetWritableBook(ctx, accountID, bookPublicID)
		if err != nil {
			return err
		}
		st := &out.FinanceCreditCardStatement
		if err := rr.db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("book_id=? AND public_id=?", book.ID, statementPublicID).First(st).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return notFound("账单不存在")
			}
			return err
		}
		var record model.FinanceIdempotencyRecord
		now := time.Now().UTC()
		if input.IdempotencyKey != "" {
			const route = "/api/v1/books/{bookId}/statements/{statementId}/repayments"
			body, err := json.Marshal([]any{bookPublicID, statementPublicID, input})
			if err != nil {
				return err
			}
			record = model.FinanceIdempotencyRecord{AccountID: accountID, Method: "POST", CanonicalRoute: route, Key: input.IdempotencyKey, BodyHash: identityHash(string(body)), OwnerToken: newPublicID(), Status: "processing", ResponseJSON: "{}", ExpiresAt: now.Add(time.Minute), CreatedAt: now, UpdatedAt: now}
			claim := rr.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&record)
			if claim.Error != nil {
				return claim.Error
			}
			if claim.RowsAffected == 0 {
				var existing model.FinanceIdempotencyRecord
				if err := rr.db.Where("account_id=? AND method='POST' AND canonical_route=? AND key=?", accountID, route, input.IdempotencyKey).First(&existing).Error; err != nil {
					return err
				}
				if existing.BodyHash != record.BodyHash {
					return conflict("同一幂等键不能用于不同请求")
				}
				if existing.Status != "completed" {
					return conflict("请求正在处理中")
				}
				return json.Unmarshal([]byte(existing.ResponseJSON), out)
			}
			if input.Version != st.Version {
				return conflict("账单版本冲突，请刷新")
			}
		}
		if input.AmountFen > st.TotalFen-st.PaidFen {
			return encode.NewFinanceError(encode.FinanceValidation, "还款金额超过未还金额")
		}
		var source, destination model.FinanceAccount
		q := rr.db.Where("book_id=? AND type IN ?", book.ID, []string{"cash", "debit"})
		if input.SourceAccountID != "" {
			q = q.Where("public_id=?", input.SourceAccountID)
		}
		if err := q.Order("id").First(&source).Error; err != nil {
			return encode.NewFinanceError(encode.FinanceValidation, "请先选择有效的现金或储蓄账户")
		}
		if err := rr.db.Where("id=? AND book_id=? AND type='credit'", st.AccountID, book.ID).First(&destination).Error; err != nil {
			return encode.NewFinanceError(encode.FinanceValidation, "账单关联的信用账户无效")
		}
		created, err := rr.createLinkedRepayment(ctx, accountID, bookPublicID, st, TransactionInput{Merchant: "信用卡还款", Kind: "repayment", AmountFen: input.AmountFen, SourceAccountID: source.PublicID, DestinationAccountID: destination.PublicID, OccurredAt: input.OccurredAt})
		if err != nil {
			return err
		}
		out.CardID = destination.PublicID
		out.TransactionID = created.ID
		if input.IdempotencyKey == "" {
			return nil
		}
		payload, err := json.Marshal(out)
		if err != nil {
			return err
		}
		return rr.db.Model(&record).Updates(map[string]any{"status": "completed", "response_json": string(payload), "expires_at": now.Add(24 * time.Hour), "updated_at": now}).Error
	})
	return out, err
}

// Callers hold the statement lock in the transaction that also posts the ledger entry.
func (r *repository) createLinkedRepayment(ctx context.Context, id uint, book string, st *model.FinanceCreditCardStatement, input TransactionInput) (*TransactionDTO, error) {
	repayment := model.FinanceStatementRepayment{PublicID: newPublicID(), BookID: st.BookID, StatementID: st.ID, AmountFen: input.AmountFen, OccurredAt: input.OccurredAt.UTC(), CreatedBy: id, CreatedAt: time.Now().UTC()}
	if err := r.db.Create(&repayment).Error; err != nil {
		return nil, err
	}
	created, err := r.createTransaction(ctx, id, book, input, &repayment.ID)
	if err != nil {
		return nil, err
	}
	return created, r.adjustPaid(st, input.AmountFen)
}

func (r *repository) adjustPaid(st *model.FinanceCreditCardStatement, delta int64) error {
	if delta > st.TotalFen-st.PaidFen {
		return conflict("恢复还款将超过账单未还金额")
	}
	if st.PaidFen+delta < 0 {
		return conflict("账单已还金额异常")
	}
	st.PaidFen += delta
	st.Status = "partial"
	if st.PaidFen == 0 {
		st.Status = "open"
	} else if st.PaidFen == st.TotalFen {
		st.Status = "paid"
	}
	st.Version++
	st.UpdatedAt = time.Now().UTC()
	return r.db.Save(st).Error
}

func (r *repository) repaymentInfo(ctx context.Context, v *model.FinanceTransaction) (string, string, error) {
	if v.Kind != "repayment" {
		return "", "", nil
	}
	var link types.FinanceRepaymentLink
	err := r.db.WithContext(ctx).Where("transaction_id=? AND book_id=?", v.ID, v.BookID).First(&link).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "legacy", "", nil
	}
	if err != nil {
		return "", "", err
	}
	if link.StatementRepaymentID == nil {
		return "standalone", "", nil
	}
	var st model.FinanceCreditCardStatement
	err = r.db.WithContext(ctx).Model(&st).Select("finance_credit_card_statements.public_id").Joins("JOIN finance_statement_repayments p ON p.statement_id=finance_credit_card_statements.id AND p.book_id=finance_credit_card_statements.book_id").Where("p.id=? AND p.book_id=? AND p.amount_fen=?", *link.StatementRepaymentID, v.BookID, v.AmountFen).Take(&st).Error
	if err != nil {
		return "", "", err
	}
	return "linked", st.PublicID, nil
}

func (r *repository) changeDeletion(ctx context.Context, accountID uint, bookPublicID, publicID string, version int64, restore bool) (*TransactionDTO, error) {
	var out *TransactionDTO
	err := r.WithinTransaction(ctx, func(repo Repository) error {
		rr := repo.(*repository)
		book, err := rr.GetWritableBook(ctx, accountID, bookPublicID)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		var tx model.FinanceTransaction
		q := rr.db.Unscoped().Clauses(clause.Locking{Strength: "UPDATE"}).Where("book_id=? AND public_id=? AND version=?", book.ID, publicID, version)
		var deletedAt *time.Time
		message := "交易不存在或版本冲突"
		if restore {
			q = q.Where("deleted_at>=?", now.Add(-30*24*time.Hour))
			message = "交易不可恢复或版本冲突"
		} else {
			q = q.Where("deleted_at IS NULL")
			deletedAt = &now
		}
		if err := q.First(&tx).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return conflict(message)
			}
			return err
		}
		state, statementID, err := rr.repaymentInfo(ctx, &tx)
		if err != nil {
			return err
		}
		switch state {
		case "legacy":
			return conflict("历史还款关联不明，无法删除或恢复")
		case "linked":
			var st model.FinanceCreditCardStatement
			if err := rr.db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("book_id=? AND public_id=?", book.ID, statementID).First(&st).Error; err != nil {
				return err
			}
			delta := -tx.AmountFen
			if restore {
				delta = tx.AmountFen
			}
			if err := rr.adjustPaid(&st, delta); err != nil {
				return err
			}
		}
		res := rr.db.Unscoped().Model(&tx).Where("version=?", version).Updates(map[string]any{"deleted_at": deletedAt, "version": version + 1, "updated_at": now})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return conflict(message)
		}
		if restore {
			out, err = rr.GetTransaction(ctx, accountID, bookPublicID, publicID)
		}
		return err
	})
	return out, err
}
