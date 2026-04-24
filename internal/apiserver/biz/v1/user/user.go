// Copyright 2024 孔令飞 <colin404@foxmail.com>. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file. The original repo for
// this file is https://github.com/onexstack/miniblog. The professional
// version of this repository is https://github.com/onexstack/onex.

package user

//go:generate mockgen -destination mock_user.go -package user github.com/onexstack/miniblog/internal/apiserver/biz/v1/user UserBiz

import (
	"context"

	"github.com/jinzhu/copier"
	"github.com/onexstack/onexstack/pkg/authn"
	"github.com/onexstack/onexstack/pkg/authz"
	"github.com/onexstack/onexstack/pkg/store/where"
	"github.com/onexstack/onexstack/pkg/token"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/onexstack/miniblog/internal/apiserver/model"
	"github.com/onexstack/miniblog/internal/apiserver/pkg/cache"
	"github.com/onexstack/miniblog/internal/apiserver/pkg/conversion"
	"github.com/onexstack/miniblog/internal/apiserver/store"
	"github.com/onexstack/miniblog/internal/pkg/contextx"
	"github.com/onexstack/miniblog/internal/pkg/errno"
	"github.com/onexstack/miniblog/internal/pkg/known"
	"github.com/onexstack/miniblog/internal/pkg/log"
	apiv1 "github.com/onexstack/miniblog/pkg/api/apiserver/v1"
)

// UserBiz 定义处理用户请求所需的方法.
type UserBiz interface {
	Create(ctx context.Context, rq *apiv1.CreateUserRequest) (*apiv1.CreateUserResponse, error)
	Update(ctx context.Context, rq *apiv1.UpdateUserRequest) (*apiv1.UpdateUserResponse, error)
	Delete(ctx context.Context, rq *apiv1.DeleteUserRequest) (*apiv1.DeleteUserResponse, error)
	Get(ctx context.Context, rq *apiv1.GetUserRequest) (*apiv1.GetUserResponse, error)
	List(ctx context.Context, rq *apiv1.ListUserRequest) (*apiv1.ListUserResponse, error)

	UserExpansion
}

// UserExpansion 定义用户操作的扩展方法.
type UserExpansion interface {
	Login(ctx context.Context, rq *apiv1.LoginRequest) (*apiv1.LoginResponse, error)
	RefreshToken(ctx context.Context, rq *apiv1.RefreshTokenRequest) (*apiv1.RefreshTokenResponse, error)
	ChangePassword(ctx context.Context, rq *apiv1.ChangePasswordRequest) (*apiv1.ChangePasswordResponse, error)
	ListWithBadPerformance(ctx context.Context, rq *apiv1.ListUserRequest) (*apiv1.ListUserResponse, error)
}

// userBiz 是 UserBiz 接口的实现.
type userBiz struct {
	store store.IStore
	authz *authz.Authz
	cache cache.Cache
}

// 确保 userBiz 实现了 UserBiz 接口.
var _ UserBiz = (*userBiz)(nil)

func New(store store.IStore, authz *authz.Authz, cache cache.Cache) *userBiz {
	return &userBiz{store: store, authz: authz, cache: cache}
}

// Login 实现 UserBiz 接口中的 Login 方法.
func (b *userBiz) Login(ctx context.Context, rq *apiv1.LoginRequest) (*apiv1.LoginResponse, error) {
	// 获取登录用户的所有信息
	whr := where.F("username", rq.GetUsername())
	userM, err := b.store.User().Get(ctx, whr)
	if err != nil {
		return nil, errno.ErrUserNotFound
	}

	// 对比传入的明文密码和数据库中已加密过的密码是否匹配
	if err := authn.Compare(userM.Password, rq.GetPassword()); err != nil {
		log.W(ctx).Errorw("Failed to compare password", "err", err)
		return nil, errno.ErrPasswordInvalid
	}

	// 如果匹配成功，说明登录成功，签发 token 并返回
	tokenStr, expireAt, err := token.Sign(userM.UserID)
	if err != nil {
		log.W(ctx).Errorw("Failed to sign token", "err", err)
		return nil, errno.ErrSignToken
	}

	return &apiv1.LoginResponse{Token: tokenStr, ExpireAt: timestamppb.New(expireAt)}, nil
}

// RefreshToken 用于刷新用户的身份验证令牌.
// 当用户的令牌即将过期时，可以调用此方法生成一个新的令牌.
func (b *userBiz) RefreshToken(ctx context.Context, rq *apiv1.RefreshTokenRequest) (*apiv1.RefreshTokenResponse, error) {
	tokenStr, expireAt, err := token.Sign(contextx.UserID(ctx))
	if err != nil {
		log.W(ctx).Errorw("Failed to sign token", "err", err)
		return nil, errno.ErrSignToken
	}

	return &apiv1.RefreshTokenResponse{Token: tokenStr, ExpireAt: timestamppb.New(expireAt)}, nil
}

// ChangePassword 实现 UserBiz 接口中的 ChangePassword 方法.
func (b *userBiz) ChangePassword(ctx context.Context, rq *apiv1.ChangePasswordRequest) (*apiv1.ChangePasswordResponse, error) {
	userM, err := b.store.User().Get(ctx, where.T(ctx))
	if err != nil {
		return nil, err
	}

	if err := authn.Compare(userM.Password, rq.GetOldPassword()); err != nil {
		log.W(ctx).Errorw("Failed to compare password", "err", err)
		return nil, errno.ErrPasswordInvalid
	}

	userM.Password, _ = authn.Encrypt(rq.GetNewPassword())
	if err := b.store.User().Update(ctx, userM); err != nil {
		return nil, err
	}

	return &apiv1.ChangePasswordResponse{}, nil
}

// Create 实现 UserBiz 接口中的 Create 方法.
func (b *userBiz) Create(ctx context.Context, rq *apiv1.CreateUserRequest) (*apiv1.CreateUserResponse, error) {
	var userM model.UserM
	_ = copier.Copy(&userM, rq)

	if _, err := b.authz.AddGroupingPolicy(userM.UserID, known.RoleUser); err != nil {
		log.W(ctx).Errorw("Failed to add grouping policy for user", "user", userM.UserID, "role", known.RoleUser)
		return nil, errno.ErrAddRole.WithMessage(err.Error())
	}

	err := b.store.TX(ctx, func(txCtx context.Context) error {
		return b.store.User().Create(txCtx, &userM)
	})

	if err != nil {
		_, _ = b.authz.RemoveGroupingPolicy(userM.UserID, known.RoleUser)
		log.W(ctx).Errorw("Failed to create user, rolling back role assignment", "user", userM.UserID, "err", err)
		return nil, err
	}

	b.cache.DeleteByPrefix(ctx, cache.PrefixUserList)

	return &apiv1.CreateUserResponse{UserID: userM.UserID}, nil
}

// Update 实现 UserBiz 接口中的 Update 方法.
func (b *userBiz) Update(ctx context.Context, rq *apiv1.UpdateUserRequest) (*apiv1.UpdateUserResponse, error) {
	userM, err := b.store.User().Get(ctx, where.T(ctx))
	if err != nil {
		return nil, err
	}

	if rq.Username != nil {
		userM.Username = rq.GetUsername()
	}
	if rq.Email != nil {
		userM.Email = rq.GetEmail()
	}
	if rq.Nickname != nil {
		userM.Nickname = rq.GetNickname()
	}
	if rq.Phone != nil {
		userM.Phone = rq.GetPhone()
	}

	if err := b.store.User().Update(ctx, userM); err != nil {
		return nil, err
	}

	b.cache.DeleteByPrefix(ctx, cache.PrefixUserList)

	return &apiv1.UpdateUserResponse{}, nil
}

// Delete 实现 UserBiz 接口中的 Delete 方法.
func (b *userBiz) Delete(ctx context.Context, rq *apiv1.DeleteUserRequest) (*apiv1.DeleteUserResponse, error) {
	userID := rq.GetUserID()

	if _, err := b.authz.RemoveGroupingPolicy(userID, known.RoleUser); err != nil {
		log.W(ctx).Errorw("Failed to remove grouping policy for user", "user", userID, "role", known.RoleUser)
		return nil, errno.ErrRemoveRole.WithMessage(err.Error())
	}

	err := b.store.TX(ctx, func(txCtx context.Context) error {
		return b.store.User().Delete(txCtx, where.F("userID", userID))
	})

	if err != nil {
		_, _ = b.authz.AddGroupingPolicy(userID, known.RoleUser)
		log.W(ctx).Errorw("Failed to delete user, restoring role assignment", "user", userID, "err", err)
		return nil, err
	}

	b.cache.DeleteByPrefix(ctx, cache.PrefixUserList)

	return &apiv1.DeleteUserResponse{}, nil
}

// Get 实现 UserBiz 接口中的 Get 方法.
func (b *userBiz) Get(ctx context.Context, rq *apiv1.GetUserRequest) (*apiv1.GetUserResponse, error) {
	userM, err := b.store.User().Get(ctx, where.T(ctx))
	if err != nil {
		return nil, err
	}

	return &apiv1.GetUserResponse{User: conversion.UserModelToUserV1(userM)}, nil
}

// List 实现 UserBiz 接口中的 List 方法.
func (b *userBiz) List(ctx context.Context, rq *apiv1.ListUserRequest) (*apiv1.ListUserResponse, error) {
	isAdmin := contextx.Username(ctx) == known.AdminUsername
	cacheKey := cache.GenerateKey(cache.PrefixUserList, rq.GetOffset(), rq.GetLimit(), isAdmin)

	var cachedResp apiv1.ListUserResponse
	if b.cache.Get(ctx, cacheKey, &cachedResp) {
		log.W(ctx).Debugw("Get users from cache", "count", len(cachedResp.Users))
		return &cachedResp, nil
	}

	whr := where.P(int(rq.GetOffset()), int(rq.GetLimit()))
	if !isAdmin {
		whr.T(ctx)
	}

	count, userList, err := b.store.User().List(ctx, whr)
	if err != nil {
		return nil, err
	}

	userIDs := make([]string, 0, len(userList))
	for _, user := range userList {
		userIDs = append(userIDs, user.UserID)
	}

	postCountMap, err := b.store.Post().CountByUserIDs(ctx, userIDs)
	if err != nil {
		log.W(ctx).Errorw("Failed to count posts by userIDs", "err", err)
		return nil, err
	}

	users := make([]*apiv1.User, 0, len(userList))
	for _, userM := range userList {
		converted := conversion.UserModelToUserV1(userM)
		if postCount, ok := postCountMap[userM.UserID]; ok {
			converted.PostCount = postCount
		}
		users = append(users, converted)
	}

	log.W(ctx).Debugw("Get users from backend storage", "count", len(users))

	resp := &apiv1.ListUserResponse{TotalCount: count, Users: users}
	if count > 0 {
		b.cache.Set(ctx, cacheKey, resp)
	}

	return resp, nil
}

// ListWithBadPerformance 是性能较差的实现方式（已废弃）.
func (b *userBiz) ListWithBadPerformance(ctx context.Context, rq *apiv1.ListUserRequest) (*apiv1.ListUserResponse, error) {
	whr := where.P(int(rq.GetOffset()), int(rq.GetLimit()))
	if contextx.Username(ctx) != known.AdminUsername {
		whr.T(ctx)
	}

	count, userList, err := b.store.User().List(ctx, whr)
	if err != nil {
		return nil, err
	}

	users := make([]*apiv1.User, 0, len(userList))
	for _, user := range userList {
		count, _, err := b.store.Post().List(ctx, where.T(ctx))
		if err != nil {
			return nil, err
		}

		converted := conversion.UserModelToUserV1(user)
		converted.PostCount = count
		users = append(users, converted)
	}

	log.W(ctx).Debugw("Get users from backend storage", "count", len(users))

	return &apiv1.ListUserResponse{TotalCount: count, Users: users}, nil
}
