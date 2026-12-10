package server

import (
	commonClient "common/pkg/client"
	"common/pkg/constant"
	commonenum "common/pkg/enum"
	"common/pkg/server"
	servermiddleware "common/pkg/server/middleware"
	bffbadgev1 "common/proto/gen/bff_bbs/badge/v1"
	bbscontentv1 "common/proto/gen/bff_bbs/content/v1"
	platformv1 "common/proto/gen/bff_bbs/platform/v1"
	bbsuserv1 "common/proto/gen/bff_bbs/user/v1"
	bbsv1 "common/proto/gen/bff_bbs/v1"
	cerrors "common/proto/gen/common/errors/v1"
	commonv1 "common/proto/gen/common/v1"
	userv1 "common/proto/gen/user/v1"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	stdhttp "net/http"
	"strings"

	"bff_bbs/internal/config"

	"github.com/go-kratos/kratos/contrib/middleware/validate/v3"
	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/middleware/selector"
	"github.com/go-kratos/kratos/v3/transport"
	kratoshttp "github.com/go-kratos/kratos/v3/transport/http"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func NewHTTPAuthMiddlewares(authClient userv1.AuthServiceClient) []middleware.Middleware {
	publicOperations := map[string]struct{}{
		bffbadgev1.OperationBadgeServiceRenderPublishedBadge:              {},
		bbsuserv1.OperationAuthServiceRegister:                            {},
		bbsuserv1.OperationAuthServiceLogin:                               {},
		bbsuserv1.OperationAuthServiceRefreshToken:                        {},
		bbsuserv1.OperationAuthServiceCheckRegistrationAvailability:       {},
		bbsuserv1.OperationAuthServiceStartPasswordReset:                  {},
		bbsuserv1.OperationAuthServiceCompletePasswordReset:               {},
		bbsuserv1.OperationAccountServiceAvatarAccount:                    {},
		platformv1.OperationLocationServiceGetCurrentLocation:             {},
		platformv1.OperationHolidayServiceGetCurrentHoliday:               {},
		commonv1.OperationCommonSystemServiceHealthSystem:                 {},
		bbscontentv1.OperationArticleSearchServiceSearchArticles:          {},
		bbsv1.OperationSystemConfigurationServiceGetBusinessConfiguration: {},
	}
	optionalAuthOperations := map[string]struct{}{
		bbscontentv1.OperationArticleServiceListArticles:             {},
		bbscontentv1.OperationArticleServiceGetArticle:               {},
		bbscontentv1.OperationCommentServiceListComments:             {},
		bbscontentv1.OperationCommentServiceListCommentThreads:       {},
		bbscontentv1.OperationCommentServiceListCommentReplies:       {},
		bbscontentv1.OperationCommentServiceListCommentTimeline:      {},
		bbscontentv1.OperationDomainServiceListDomains:               {},
		bbscontentv1.OperationTagServiceListTags:                     {},
		bbscontentv1.OperationTagServiceListArticleTags:              {},
		bbscontentv1.OperationPostscriptServiceListPostscripts:       {},
		bbscontentv1.OperationMoonbreezeServicePagePublicMoonbreezes: {},
		bbscontentv1.OperationMoonbreezeServicePageMemberMoonbreezes: {},
		bbsuserv1.OperationOtpServiceSendEmailOtp:                    {},
		bbsuserv1.OperationOtpServiceSendPhoneOtp:                    {},
		bbsuserv1.OperationRelationServiceGetStatusRelation:          {},
		bbsuserv1.OperationAccountServiceGetProfile:                  {},
		bbsuserv1.OperationAccountServiceListFollowing:               {},
		bbsuserv1.OperationAccountServiceListFollowers:               {},
		bbsuserv1.OperationAccountServiceListPointRecords:            {},
	}
	noStoreOperations := map[string]struct{}{
		bbsuserv1.OperationAuthServiceLogin:        {},
		bbsuserv1.OperationAuthServiceRefreshToken: {},
	}
	for operation := range optionalAuthOperations {
		if _, ok := publicOperations[operation]; ok {
			panic(fmt.Sprintf("bbs http operation auth group conflict: %s is both public and optional", operation))
		}
	}
	authRequiredMatch := func(_ context.Context, operation string) bool {
		if !strings.HasPrefix(operation, "/common.api.app.bff_bbs.") {
			return false
		}
		if _, ok := publicOperations[operation]; ok {
			return false
		}
		if _, ok := optionalAuthOperations[operation]; ok {
			return false
		}
		return true
	}
	optionalAuthMatch := func(_ context.Context, operation string) bool {
		_, ok := optionalAuthOperations[operation]
		return ok
	}
	noStoreMatch := func(_ context.Context, operation string) bool {
		_, ok := noStoreOperations[operation]
		return ok
	}
	responseCachePolicy := func(next middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			if response, ok := kratoshttp.ResponseWriterFromServerContext(ctx); ok {
				header := response.Header()
				header.Add("Vary", "Authorization")
				request, hasRequest := kratoshttp.RequestFromServerContext(ctx)
				requestTransport, hasTransport := transport.FromServerContext(ctx)
				operation := ""
				if hasTransport {
					operation = requestTransport.Operation()
				}
				if noStoreMatch(ctx, operation) || authRequiredMatch(ctx, operation) || (hasRequest && request.Header.Get("Authorization") != "") {
					header.Set("Cache-Control", "private, no-store")
				}
			}
			return next(ctx, req)
		}
	}

	return []middleware.Middleware{
		responseCachePolicy,
		selector.Server(servermiddleware.OptionalUserAuthMiddleware(authClient, commonenum.LoginRealmBBS)).Match(optionalAuthMatch).Build(),
		selector.Server(servermiddleware.UserAuthMiddleware(authClient, commonenum.LoginRealmBBS)).Match(authRequiredMatch).Build(),
	}
}

func NewHTTPServer(
	c *config.Bootstrap,
	logger *slog.Logger,
	obs *commonClient.Observer,
	services []server.Service,
	authClient userv1.AuthServiceClient,
) *kratoshttp.Server {
	middlewares := make([]middleware.Middleware, 0, 5)
	middlewares = append(middlewares,
		servermiddleware.RequestLogContextMiddleware(),
		obs.ServerMiddleware(),
		recovery.Recovery(),
	)
	middlewares = append(middlewares, NewHTTPAuthMiddlewares(authClient)...)
	middlewares = append(middlewares, validate.ProtoValidate())

	errorMessages := NewBBSErrorMessages()
	var opts = []kratoshttp.ServerOption{
		kratoshttp.Filter(servermiddleware.HTTPTraceMiddleware(), servermiddleware.HTTPAccessLogMiddleware(logger)),
		kratoshttp.Middleware(middlewares...),
		kratoshttp.RequestDecoder(server.ProtoJSONRequestDecoder),
		kratoshttp.ResponseEncoder(server.HttpRespEncoder),
		kratoshttp.ErrorEncoder(server.HttpErrorEncoder(func(r *stdhttp.Request, code cerrors.BusinessErrorCode, data json.RawMessage) string {
			return errorMessages.Resolve(r, code, data)
		})),
	}
	if c.GetHttp().GetNetwork() != "" {
		opts = append(opts, kratoshttp.Network(c.GetHttp().GetNetwork()))
	}
	if c.GetHttp().GetHost() != "" && c.GetHttp().GetPort() != 0 {
		opts = append(opts, kratoshttp.Address(fmt.Sprintf("%s:%d", c.GetHttp().GetHost(), c.GetHttp().GetPort())))
	}
	if c.GetHttp().GetTimeout() != nil {
		opts = append(opts, kratoshttp.Timeout(c.GetHttp().GetTimeout().AsDuration()))
	}
	srv := kratoshttp.NewServer(opts...)
	if obsConf := c.GetObservability(); obsConf != nil && obsConf.GetEnableMetrics() {
		srv.Handle("/metrics", promhttp.Handler())
		logger.Info("metrics endpoint registered", slog.String(constant.LogFieldPath, "/metrics"))
	}
	for _, s := range services {
		s.RegisterHTTP(srv)
	}
	return srv
}
