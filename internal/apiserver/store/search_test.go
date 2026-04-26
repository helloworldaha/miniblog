// Copyright 2024 孔令飞 <colin404@foxmail.com>. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file. The original repo for
// this file is https://github.com/onexstack/miniblog. The professional
// version of this repository is https://github.com/onexstack/onex.

package store

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/onexstack/miniblog/internal/apiserver/model"
)

func setupTestDB(t *testing.T) *datastore {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	err = db.AutoMigrate(&model.UserM{}, &model.PostM{})
	if err != nil {
		t.Fatalf("Failed to migrate test database: %v", err)
	}

	return &datastore{core: db}
}

func TestUserSearch(t *testing.T) {
	ds := setupTestDB(t)
	userStore := newUserStore(ds)

	testUsers := []*model.UserM{
		{
			UserID:    "user-001",
			Username:  "admin",
			Password:  "pass123",
			Nickname:  "Administrator",
			Email:     "admin@example.com",
			Phone:     "13800138001",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			UserID:    "user-002",
			Username:  "testuser",
			Password:  "pass123",
			Nickname:  "Test User",
			Email:     "test@example.com",
			Phone:     "13800138002",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			UserID:    "user-003",
			Username:  "guest",
			Password:  "pass123",
			Nickname:  "Guest User",
			Email:     "guest@example.com",
			Phone:     "13800138003",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	for _, u := range testUsers {
		err := userStore.Create(context.Background(), u)
		assert.NoError(t, err)
	}

	t.Run("ExactMatchSearch", func(t *testing.T) {
		opts := &SearchOptions{
			Keyword: "admin",
			Field:   "username",
			Fuzzy:   false,
			Offset:  0,
			Limit:   10,
		}
		count, users, err := userStore.Search(context.Background(), opts)
		assert.NoError(t, err)
		assert.Equal(t, int64(1), count)
		assert.Len(t, users, 1)
		assert.Equal(t, "admin", users[0].Username)
	})

	t.Run("FuzzySearch", func(t *testing.T) {
		opts := &SearchOptions{
			Keyword: "user",
			Field:   "username",
			Fuzzy:   true,
			Offset:  0,
			Limit:   10,
		}
		count, users, err := userStore.Search(context.Background(), opts)
		assert.NoError(t, err)
		assert.Equal(t, int64(1), count)
		assert.Len(t, users, 1)
		assert.Equal(t, "testuser", users[0].Username)
	})

	t.Run("SortByUsernameAsc", func(t *testing.T) {
		opts := &SearchOptions{
			SortBy:    "username",
			SortOrder: "asc",
			Offset:    0,
			Limit:     10,
		}
		count, users, err := userStore.Search(context.Background(), opts)
		assert.NoError(t, err)
		assert.Equal(t, int64(3), count)
		assert.Len(t, users, 3)
		assert.Equal(t, "admin", users[0].Username)
		assert.Equal(t, "guest", users[1].Username)
		assert.Equal(t, "testuser", users[2].Username)
	})

	t.Run("SortByUsernameDesc", func(t *testing.T) {
		opts := &SearchOptions{
			SortBy:    "username",
			SortOrder: "desc",
			Offset:    0,
			Limit:     10,
		}
		count, users, err := userStore.Search(context.Background(), opts)
		assert.NoError(t, err)
		assert.Equal(t, int64(3), count)
		assert.Len(t, users, 3)
		assert.Equal(t, "testuser", users[0].Username)
		assert.Equal(t, "guest", users[1].Username)
		assert.Equal(t, "admin", users[2].Username)
	})

	t.Run("Pagination", func(t *testing.T) {
		opts := &SearchOptions{
			SortBy:    "username",
			SortOrder: "asc",
			Offset:    1,
			Limit:     1,
		}
		count, users, err := userStore.Search(context.Background(), opts)
		assert.NoError(t, err)
		assert.Equal(t, int64(3), count)
		assert.Len(t, users, 1)
		assert.Equal(t, "guest", users[0].Username)
	})

	t.Run("SearchWithInvalidField", func(t *testing.T) {
		opts := &SearchOptions{
			Keyword: "admin",
			Field:   "invalid_field",
			Fuzzy:   false,
			Offset:  0,
			Limit:   10,
		}
		count, users, err := userStore.Search(context.Background(), opts)
		assert.NoError(t, err)
		assert.Equal(t, int64(3), count)
		assert.Len(t, users, 3)
	})
}

func TestPostSearch(t *testing.T) {
	ds := setupTestDB(t)
	postStore := newPostStore(ds)

	testPosts := []*model.PostM{
		{
			PostID:    "post-001",
			UserID:    "user-001",
			Title:     "Getting Started with Go",
			Content:   "Go is a programming language...",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			PostID:    "post-002",
			UserID:    "user-001",
			Title:     "Advanced Go Programming",
			Content:   "Advanced topics in Go...",
			CreatedAt: time.Now().Add(-time.Hour),
			UpdatedAt: time.Now().Add(-time.Hour),
		},
		{
			PostID:    "post-003",
			UserID:    "user-002",
			Title:     "Introduction to Gin",
			Content:   "Gin is a web framework...",
			CreatedAt: time.Now().Add(-2 * time.Hour),
			UpdatedAt: time.Now().Add(-2 * time.Hour),
		},
	}

	for _, p := range testPosts {
		err := postStore.Create(context.Background(), p)
		assert.NoError(t, err)
	}

	t.Run("ExactMatchSearch", func(t *testing.T) {
		opts := &SearchOptions{
			Keyword: "Getting Started with Go",
			Field:   "title",
			Fuzzy:   false,
			Offset:  0,
			Limit:   10,
		}
		count, posts, err := postStore.Search(context.Background(), opts)
		assert.NoError(t, err)
		assert.Equal(t, int64(1), count)
		assert.Len(t, posts, 1)
		assert.Equal(t, "Getting Started with Go", posts[0].Title)
	})

	t.Run("FuzzySearch", func(t *testing.T) {
		opts := &SearchOptions{
			Keyword: "Go",
			Field:   "title",
			Fuzzy:   true,
			Offset:  0,
			Limit:   10,
		}
		count, posts, err := postStore.Search(context.Background(), opts)
		assert.NoError(t, err)
		assert.Equal(t, int64(2), count)
		assert.Len(t, posts, 2)
	})

	t.Run("SortByTitleAsc", func(t *testing.T) {
		opts := &SearchOptions{
			SortBy:    "title",
			SortOrder: "asc",
			Offset:    0,
			Limit:     10,
		}
		count, posts, err := postStore.Search(context.Background(), opts)
		assert.NoError(t, err)
		assert.Equal(t, int64(3), count)
		assert.Len(t, posts, 3)
		assert.Equal(t, "Advanced Go Programming", posts[0].Title)
		assert.Equal(t, "Getting Started with Go", posts[1].Title)
		assert.Equal(t, "Introduction to Gin", posts[2].Title)
	})

	t.Run("Pagination", func(t *testing.T) {
		opts := &SearchOptions{
			SortBy:    "title",
			SortOrder: "asc",
			Offset:    1,
			Limit:     1,
		}
		count, posts, err := postStore.Search(context.Background(), opts)
		assert.NoError(t, err)
		assert.Equal(t, int64(3), count)
		assert.Len(t, posts, 1)
		assert.Equal(t, "Getting Started with Go", posts[0].Title)
	})
}
