// Copyright 2024 孔令飞 <colin404@foxmail.com>. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file. The original repo for
// this file is https://github.com/onexstack/miniblog. The professional
// version of this repository is https://github.com/onexstack/onex.

// nolint: dupl
package store

import (
	"context"

	genericstore "github.com/onexstack/onexstack/pkg/store"
	"github.com/onexstack/onexstack/pkg/store/where"

	"github.com/onexstack/miniblog/internal/apiserver/model"
)

// PostStore 定义了 post 模块在 store 层所实现的方法.
type PostStore interface {
	Create(ctx context.Context, obj *model.PostM) error
	Update(ctx context.Context, obj *model.PostM) error
	Delete(ctx context.Context, opts *where.Options) error
	Get(ctx context.Context, opts *where.Options) (*model.PostM, error)
	List(ctx context.Context, opts *where.Options) (int64, []*model.PostM, error)

	PostExpansion
}

// PostExpansion 定义了帖子操作的附加方法.
type PostExpansion interface {
	CountByUserIDs(ctx context.Context, userIDs []string) (map[string]int64, error)
}

// postStore 是 PostStore 接口的实现.
type postStore struct {
	*genericstore.Store[model.PostM]
	store *datastore
}

// 确保 postStore 实现了 PostStore 接口.
var _ PostStore = (*postStore)(nil)

// newPostStore 创建 postStore 的实例.
func newPostStore(store *datastore) *postStore {
	return &postStore{
		Store: genericstore.NewStore[model.PostM](store, NewLogger()),
		store: store,
	}
}

type postCountResult struct {
	UserID string `gorm:"column:userID"`
	Count  int64  `gorm:"column:count"`
}

// CountByUserIDs 批量统计多个用户的文章数量.
func (s *postStore) CountByUserIDs(ctx context.Context, userIDs []string) (map[string]int64, error) {
	if len(userIDs) == 0 {
		return map[string]int64{}, nil
	}

	var results []postCountResult
	err := s.store.DB(ctx).
		Model(&model.PostM{}).
		Select("userID, COUNT(*) as count").
		Where("userID IN ?", userIDs).
		Group("userID").
		Scan(&results).Error

	if err != nil {
		return nil, err
	}

	countMap := make(map[string]int64, len(results))
	for _, r := range results {
		countMap[r.UserID] = r.Count
	}

	return countMap, nil
}
