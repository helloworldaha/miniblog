// Copyright 2024 孔令飞 <colin404@foxmail.com>. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file. The original repo for
// this file is https://github.com/onexstack/miniblog. The professional
// version of this repository is https://github.com/onexstack/onex.

// nolint: dupl
package store

import (
	"context"
	"strings"

	genericstore "github.com/onexstack/onexstack/pkg/store"
	"github.com/onexstack/onexstack/pkg/store/where"
	"gorm.io/gorm"

	"github.com/onexstack/miniblog/internal/apiserver/model"
	"github.com/onexstack/miniblog/internal/pkg/errno"
	"github.com/onexstack/miniblog/internal/pkg/log"
)

// UserStore 定义了 user 模块在 store 层所实现的方法.
type UserStore interface {
	Create(ctx context.Context, obj *model.UserM) error
	Update(ctx context.Context, obj *model.UserM) error
	Delete(ctx context.Context, opts *where.Options) error
	Get(ctx context.Context, opts *where.Options) (*model.UserM, error)
	List(ctx context.Context, opts *where.Options) (int64, []*model.UserM, error)

	UserExpansion
}

// UserExpansion 定义了用户操作的附加方法.
type UserExpansion interface {
	Search(ctx context.Context, opts *SearchOptions) (int64, []*model.UserM, error)
}

// SearchOptions 定义搜索选项，用于支持搜索、排序、分页等功能.
type SearchOptions struct {
	BaseOpts   *where.Options
	Keyword    string
	Field      string
	Fuzzy      bool
	SortBy     string
	SortOrder  string
	Offset     int
	Limit      int
}

// userStore 是 UserStore 接口的实现.
type userStore struct {
	*genericstore.Store[model.UserM]
	store *datastore
}

// 确保 userStore 实现了 UserStore 接口.
var _ UserStore = (*userStore)(nil)

// newUserStore 创建 userStore 的实例.
func newUserStore(store *datastore) *userStore {
	return &userStore{
		Store: genericstore.NewStore[model.UserM](store, NewLogger()),
		store: store,
	}
}

// Search 支持按用户名搜索、排序、分页的用户查询.
// 该方法使用参数化查询防止 SQL 注入，并支持模糊查询和精确匹配.
func (s *userStore) Search(ctx context.Context, opts *SearchOptions) (count int64, ret []*model.UserM, err error) {
	var baseDB *gorm.DB
	if opts.BaseOpts != nil {
		baseDB = s.store.DB(ctx, opts.BaseOpts)
	} else {
		baseDB = s.store.DB(ctx)
	}

	countDB := baseDB
	if opts.Keyword != "" && opts.Field != "" {
		validFields := map[string]bool{
			"username": true,
			"nickname": true,
			"email":    true,
			"phone":    true,
		}
		if validFields[opts.Field] {
			if opts.Fuzzy {
				countDB = countDB.Where(opts.Field+" LIKE ?", "%"+opts.Keyword+"%")
			} else {
				countDB = countDB.Where(opts.Field+" = ?", opts.Keyword)
			}
		}
	}

	if err = countDB.Model(&model.UserM{}).Count(&count).Error; err != nil {
		log.Errorw("Failed to count users from database", "err", err)
		err = errno.ErrDBRead.WithMessage(err.Error())
		return
	}

	queryDB := countDB
	if opts.SortBy != "" {
		validSortFields := map[string]string{
			"username":  "username",
			"createdAt": "createdAt",
		}
		if field, ok := validSortFields[opts.SortBy]; ok {
			order := strings.ToUpper(opts.SortOrder)
			if order != "ASC" {
				order = "DESC"
			}
			queryDB = queryDB.Order(field + " " + order)
		}
	} else {
		queryDB = queryDB.Order("id DESC")
	}

	if opts.Limit > 0 {
		queryDB = queryDB.Limit(opts.Limit).Offset(opts.Offset)
	}

	if err = queryDB.Find(&ret).Error; err != nil {
		log.Errorw("Failed to search users from database", "err", err, "conditions", opts)
		err = errno.ErrDBRead.WithMessage(err.Error())
	}

	return
}
