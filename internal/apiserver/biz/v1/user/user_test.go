package user

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/onexstack/miniblog/internal/apiserver/model"
	"github.com/onexstack/miniblog/internal/apiserver/pkg/cache"
	"github.com/onexstack/miniblog/internal/apiserver/store"
	"github.com/onexstack/miniblog/internal/pkg/contextx"
	"github.com/onexstack/miniblog/internal/pkg/known"
	apiv1 "github.com/onexstack/miniblog/pkg/api/apiserver/v1"
)

type mockCache struct {
	items           map[string][]byte
	setCalls        []string
	getReturns      map[string]bool
	getCallCount    map[string]int
	setCallCount    map[string]int
	storeOnSet      bool
}

func newMockCache() *mockCache {
	return &mockCache{
		items:        make(map[string][]byte),
		setCalls:     make([]string, 0),
		getReturns:   make(map[string]bool),
		getCallCount: make(map[string]int),
		setCallCount: make(map[string]int),
		storeOnSet:   true,
	}
}

func newMockCacheWithoutStore() *mockCache {
	return &mockCache{
		items:        make(map[string][]byte),
		setCalls:     make([]string, 0),
		getReturns:   make(map[string]bool),
		getCallCount: make(map[string]int),
		setCallCount: make(map[string]int),
		storeOnSet:   false,
	}
}

func (m *mockCache) Get(ctx context.Context, key string, dest interface{}) bool {
	m.getCallCount[key]++
	if data, ok := m.items[key]; ok && len(data) > 0 {
		if err := json.Unmarshal(data, dest); err == nil {
			return true
		}
	}
	return m.getReturns[key]
}

func (m *mockCache) Set(ctx context.Context, key string, value interface{}, ttl ...time.Duration) {
	m.setCallCount[key]++
	m.setCalls = append(m.setCalls, key)
	if m.storeOnSet {
		if data, err := json.Marshal(value); err == nil {
			m.items[key] = data
		}
	}
}

func (m *mockCache) Delete(ctx context.Context, keys ...string) {
	for _, k := range keys {
		delete(m.items, k)
	}
}

func (m *mockCache) DeleteByPrefix(ctx context.Context, prefix string) {
	for k := range m.items {
		if len(k) >= len(prefix) && k[:len(prefix)] == prefix {
			delete(m.items, k)
		}
	}
}

func (m *mockCache) wasSetCalled(keyPrefix string) bool {
	for _, k := range m.setCalls {
		if len(k) >= len(keyPrefix) && k[:len(keyPrefix)] == keyPrefix {
			return true
		}
	}
	return false
}

func (m *mockCache) getCallCountForPrefix(keyPrefix string) int {
	count := 0
	for k, c := range m.getCallCount {
		if len(k) >= len(keyPrefix) && k[:len(keyPrefix)] == keyPrefix {
			count += c
		}
	}
	return count
}

func (m *mockCache) setCallCountForPrefix(keyPrefix string) int {
	count := 0
	for k, c := range m.setCallCount {
		if len(k) >= len(keyPrefix) && k[:len(keyPrefix)] == keyPrefix {
			count += c
		}
	}
	return count
}

func adminContext() context.Context {
	return contextx.WithUsername(context.Background(), known.AdminUsername)
}

func TestUserBiz_List_PostCountMapKeyCheck(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := store.NewMockIStore(ctrl)
	mockUserStore := store.NewMockUserStore(ctrl)
	mockPostStore := store.NewMockPostStore(ctrl)
	mockCache := newMockCacheWithoutStore()

	users := []*model.UserM{
		{UserID: "user-001", Username: "user1"},
		{UserID: "user-002", Username: "user2"},
		{UserID: "user-003", Username: "user3"},
	}

	postCountMap := map[string]int64{
		"user-001": 5,
		"user-003": 10,
	}

	mockStore.EXPECT().User().Return(mockUserStore).AnyTimes()
	mockStore.EXPECT().Post().Return(mockPostStore).AnyTimes()

	mockUserStore.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return(int64(3), users, nil)

	mockPostStore.EXPECT().
		CountByUserIDs(gomock.Any(), []string{"user-001", "user-002", "user-003"}).
		Return(postCountMap, nil)

	biz := &userBiz{
		store: mockStore,
		cache: mockCache,
	}

	ctx := adminContext()
	req := &apiv1.ListUserRequest{Offset: 0, Limit: 10}

	resp, err := biz.List(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(3), resp.TotalCount)
	assert.Len(t, resp.Users, 3)

	for _, u := range resp.Users {
		switch u.UserID {
		case "user-001":
			assert.Equal(t, int64(5), u.PostCount, "user-001 should have 5 posts")
		case "user-002":
			assert.Equal(t, int64(0), u.PostCount, "user-002 should have 0 posts (not in postCountMap)")
		case "user-003":
			assert.Equal(t, int64(10), u.PostCount, "user-003 should have 10 posts")
		}
	}

	assert.True(t, mockCache.wasSetCalled(cache.PrefixUserList), "cache should be set when count > 0")
}

func TestUserBiz_List_EmptyResultNotCached(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := store.NewMockIStore(ctrl)
	mockUserStore := store.NewMockUserStore(ctrl)
	mockPostStore := store.NewMockPostStore(ctrl)
	mockCache := newMockCacheWithoutStore()

	mockStore.EXPECT().User().Return(mockUserStore).AnyTimes()
	mockStore.EXPECT().Post().Return(mockPostStore).AnyTimes()

	mockUserStore.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return(int64(0), []*model.UserM{}, nil)

	mockPostStore.EXPECT().
		CountByUserIDs(gomock.Any(), []string{}).
		Return(map[string]int64{}, nil)

	biz := &userBiz{
		store: mockStore,
		cache: mockCache,
	}

	ctx := adminContext()
	req := &apiv1.ListUserRequest{Offset: 0, Limit: 10}

	resp, err := biz.List(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(0), resp.TotalCount)
	assert.Len(t, resp.Users, 0)

	assert.False(t, mockCache.wasSetCalled(cache.PrefixUserList), "cache should NOT be set when count = 0")
}

func TestUserBiz_List_WithPostCountAllUsers(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := store.NewMockIStore(ctrl)
	mockUserStore := store.NewMockUserStore(ctrl)
	mockPostStore := store.NewMockPostStore(ctrl)
	mockCache := newMockCacheWithoutStore()

	users := []*model.UserM{
		{UserID: "user-001", Username: "user1"},
		{UserID: "user-002", Username: "user2"},
	}

	postCountMap := map[string]int64{
		"user-001": 3,
		"user-002": 7,
	}

	mockStore.EXPECT().User().Return(mockUserStore).AnyTimes()
	mockStore.EXPECT().Post().Return(mockPostStore).AnyTimes()

	mockUserStore.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return(int64(2), users, nil)

	mockPostStore.EXPECT().
		CountByUserIDs(gomock.Any(), []string{"user-001", "user-002"}).
		Return(postCountMap, nil)

	biz := &userBiz{
		store: mockStore,
		cache: mockCache,
	}

	ctx := adminContext()
	req := &apiv1.ListUserRequest{Offset: 0, Limit: 10}

	resp, err := biz.List(ctx, req)

	assert.NoError(t, err)
	assert.Equal(t, int64(3), resp.Users[0].PostCount)
	assert.Equal(t, int64(7), resp.Users[1].PostCount)
	assert.True(t, mockCache.wasSetCalled(cache.PrefixUserList))
}

func TestUserBiz_List_CacheMissThenHit(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := store.NewMockIStore(ctrl)
	mockUserStore := store.NewMockUserStore(ctrl)
	mockPostStore := store.NewMockPostStore(ctrl)
	mockCache := newMockCache()

	users := []*model.UserM{
		{UserID: "user-001", Username: "user1"},
		{UserID: "user-002", Username: "user2"},
	}

	postCountMap := map[string]int64{
		"user-001": 5,
		"user-002": 3,
	}

	mockStore.EXPECT().User().Return(mockUserStore).AnyTimes()
	mockStore.EXPECT().Post().Return(mockPostStore).AnyTimes()

	mockUserStore.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return(int64(2), users, nil).
		Times(1)

	mockPostStore.EXPECT().
		CountByUserIDs(gomock.Any(), []string{"user-001", "user-002"}).
		Return(postCountMap, nil).
		Times(1)

	biz := &userBiz{
		store: mockStore,
		cache: mockCache,
	}

	ctx := adminContext()
	req := &apiv1.ListUserRequest{Offset: 0, Limit: 10}

	resp1, err := biz.List(ctx, req)
	assert.NoError(t, err)
	assert.NotNil(t, resp1)
	assert.Equal(t, int64(2), resp1.TotalCount)
	assert.Equal(t, 1, mockCache.getCallCountForPrefix(cache.PrefixUserList), "first call: cache.Get should be called once")
	assert.Equal(t, 1, mockCache.setCallCountForPrefix(cache.PrefixUserList), "first call: cache.Set should be called once")

	resp2, err := biz.List(ctx, req)
	assert.NoError(t, err)
	assert.NotNil(t, resp2)
	assert.Equal(t, int64(2), resp2.TotalCount)
	assert.Equal(t, 2, mockCache.getCallCountForPrefix(cache.PrefixUserList), "second call: cache.Get should be called again")
	assert.Equal(t, 1, mockCache.setCallCountForPrefix(cache.PrefixUserList), "second call: cache.Set should NOT be called again (cache hit)")

	assert.Equal(t, resp1.TotalCount, resp2.TotalCount)
	assert.Len(t, resp1.Users, len(resp2.Users))
}
