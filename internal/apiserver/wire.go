// Copyright 2024 孔令飞 <colin404@foxmail.com>. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file. The original repo for
// this file is https://github.com/onexstack/miniblog. The professional
// version of this repository is https://github.com/onexstack/onex.

//go:build wireinject
// +build wireinject

package apiserver

import (
	"github.com/google/wire"
	"github.com/onexstack/onexstack/pkg/authz"

	"github.com/onexstack/miniblog/internal/apiserver/biz"
	"github.com/onexstack/miniblog/internal/apiserver/pkg/cache"
	"github.com/onexstack/miniblog/internal/apiserver/pkg/validation"
	"github.com/onexstack/miniblog/internal/apiserver/store"
	ginmw "github.com/onexstack/miniblog/internal/pkg/middleware/gin"
	"github.com/onexstack/miniblog/internal/pkg/server"
)

func InitializeWebServer(*Config) (server.Server, error) {
	wire.Build(
		wire.NewSet(NewWebServer, wire.FieldsOf(new(*Config), "ServerMode")),
		wire.Struct(new(ServerConfig), "*"),
		wire.NewSet(store.ProviderSet, biz.ProviderSet, cache.ProviderSet),
		ProvideDB,
		validation.ProviderSet,
		wire.NewSet(
			wire.Struct(new(UserRetriever), "*"),
			wire.Bind(new(ginmw.UserRetriever), new(*UserRetriever)),
		),
		authz.ProviderSet,
	)
	return nil, nil
}
