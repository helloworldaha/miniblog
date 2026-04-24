package post

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/onexstack/onexstack/pkg/store/where"
	"go.uber.org/mock/gomock"

	"github.com/onexstack/miniblog/internal/apiserver/model"
	"github.com/onexstack/miniblog/internal/apiserver/pkg/cache"
	"github.com/onexstack/miniblog/internal/apiserver/store"
	"github.com/onexstack/miniblog/internal/pkg/contextx"
	apiv1 "github.com/onexstack/miniblog/pkg/api/apiserver/v1"
)

func init() {
	where.RegisterTenant("userID", func(ctx context.Context) string {
		return contextx.UserID(ctx)
	})
}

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

func userContext(userID string) context.Context {
	return contextx.WithUserID(context.Background(), userID)
}

func TestPostBiz_List_EmptyResultNotCached(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := store.NewMockIStore(ctrl)
	mockPostStore := store.NewMockPostStore(ctrl)
	mockCache := newMockCacheWithoutStore()

	mockStore.EXPECT().Post().Return(mockPostStore).AnyTimes()

	mockPostStore.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return(int64(0), []*model.PostM{}, nil)

	biz := &postBiz{
		store: mockStore,
		cache: mockCache,
	}

	ctx := userContext("user-001")
	req := &apiv1.ListPostRequest{Offset: 0, Limit: 10}

	resp, err := biz.List(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(0), resp.TotalCount)
	assert.Len(t, resp.Posts, 0)

	assert.False(t, mockCache.wasSetCalled(cache.PrefixPostList), "cache should NOT be set when count = 0")
}

func TestPostBiz_List_WithDataShouldBeCached(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := store.NewMockIStore(ctrl)
	mockPostStore := store.NewMockPostStore(ctrl)
	mockCache := newMockCacheWithoutStore()

	posts := []*model.PostM{
		{PostID: "post-001", Title: "Post 1"},
		{PostID: "post-002", Title: "Post 2"},
	}

	mockStore.EXPECT().Post().Return(mockPostStore).AnyTimes()

	mockPostStore.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return(int64(2), posts, nil)

	biz := &postBiz{
		store: mockStore,
		cache: mockCache,
	}

	ctx := userContext("user-001")
	req := &apiv1.ListPostRequest{Offset: 0, Limit: 10}

	resp, err := biz.List(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(2), resp.TotalCount)
	assert.Len(t, resp.Posts, 2)

	assert.True(t, mockCache.wasSetCalled(cache.PrefixPostList), "cache should be set when count > 0")
}

func TestPostBiz_List_CacheMissThenHit(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := store.NewMockIStore(ctrl)
	mockPostStore := store.NewMockPostStore(ctrl)
	mockCache := newMockCache()

	posts := []*model.PostM{
		{PostID: "post-001", Title: "Post 1"},
		{PostID: "post-002", Title: "Post 2"},
	}

	mockStore.EXPECT().Post().Return(mockPostStore).AnyTimes()

	mockPostStore.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return(int64(2), posts, nil).
		Times(1)

	biz := &postBiz{
		store: mockStore,
		cache: mockCache,
	}

	ctx := userContext("user-001")
	req := &apiv1.ListPostRequest{Offset: 0, Limit: 10}

	resp1, err := biz.List(ctx, req)
	assert.NoError(t, err)
	assert.NotNil(t, resp1)
	assert.Equal(t, int64(2), resp1.TotalCount)
	assert.Equal(t, 1, mockCache.getCallCountForPrefix(cache.PrefixPostList), "first call: cache.Get should be called once")
	assert.Equal(t, 1, mockCache.setCallCountForPrefix(cache.PrefixPostList), "first call: cache.Set should be called once")

	resp2, err := biz.List(ctx, req)
	assert.NoError(t, err)
	assert.NotNil(t, resp2)
	assert.Equal(t, int64(2), resp2.TotalCount)
	assert.Equal(t, 2, mockCache.getCallCountForPrefix(cache.PrefixPostList), "second call: cache.Get should be called again")
	assert.Equal(t, 1, mockCache.setCallCountForPrefix(cache.PrefixPostList), "second call: cache.Set should NOT be called again (cache hit)")

	assert.Equal(t, resp1.TotalCount, resp2.TotalCount)
	assert.Len(t, resp1.Posts, len(resp2.Posts))
}
