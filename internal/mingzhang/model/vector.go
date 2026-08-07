package model

import (
	"time"

	"github.com/pgvector/pgvector-go"
)

type FinanceMerchantEmbeddingV1 struct {
	ID                 uint            `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'向量样本ID'"`
	BookID             uint            `gorm:"column:book_id;not null;index;COMMENT:'账本ID'"`
	TransactionID      uint            `gorm:"column:transaction_id;not null;uniqueIndex;COMMENT:'已确认交易ID'"`
	MerchantNormalized string          `gorm:"column:merchant_normalized;size:192;not null;COMMENT:'归一化商户名'"`
	CategoryID         uint            `gorm:"column:category_id;not null;COMMENT:'用户确认分类ID'"`
	Embedding          pgvector.Vector `gorm:"column:embedding;type:vector(1536);not null;COMMENT:'1536维商户向量'"`
	CreatedAt          time.Time       `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
}

func (FinanceMerchantEmbeddingV1) TableName() string    { return "finance_merchant_embeddings_v1" }
func (FinanceMerchantEmbeddingV1) TableComment() string { return "商户分类向量样本v1" }
