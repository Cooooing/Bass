package rpc

import (
	"common/pkg/client/localrpc"
	contentv1 "common/proto/gen/content/v1"

	"google.golang.org/grpc"
)

type ContentClient struct {
	SystemConfiguration  contentv1.ContentSystemConfigurationServiceClient
	Article              contentv1.ContentArticleServiceClient
	ArticlePin           contentv1.ContentArticlePinServiceClient
	ArticlePinManagement contentv1.ContentArticlePinManagementServiceClient
	TCCArticlePin        contentv1.TCCArticlePinServiceClient
	ArticleSearch        contentv1.ContentArticleSearchServiceClient
	Comment              contentv1.ContentCommentServiceClient
	Domain               contentv1.ContentDomainServiceClient
	Outbox               contentv1.OutboxServiceClient
	Postscript           contentv1.ContentPostscriptServiceClient
	Tag                  contentv1.ContentTagServiceClient
	Moonbreeze           contentv1.ContentMoonbreezeServiceClient
	Statistics           contentv1.ContentStatisticsServiceClient
}

func NewContentClient(
	conn grpc.ClientConnInterface,
) *ContentClient {
	return &ContentClient{
		SystemConfiguration:  contentv1.NewContentSystemConfigurationServiceClient(conn),
		Article:              contentv1.NewContentArticleServiceClient(conn),
		ArticlePin:           contentv1.NewContentArticlePinServiceClient(conn),
		ArticlePinManagement: contentv1.NewContentArticlePinManagementServiceClient(conn),
		TCCArticlePin:        contentv1.NewTCCArticlePinServiceClient(conn),
		ArticleSearch:        contentv1.NewContentArticleSearchServiceClient(conn),
		Comment:              contentv1.NewContentCommentServiceClient(conn),
		Domain:               contentv1.NewContentDomainServiceClient(conn),
		Outbox:               contentv1.NewOutboxServiceClient(conn),
		Postscript:           contentv1.NewContentPostscriptServiceClient(conn),
		Tag:                  contentv1.NewContentTagServiceClient(conn),
		Moonbreeze:           contentv1.NewContentMoonbreezeServiceClient(conn),
		Statistics:           contentv1.NewContentStatisticsServiceClient(conn),
	}
}

func MountContentServices[T any](conn *localrpc.Conn, services []T) {
	for _, service := range services {
		conn.RegisterMatching(&contentv1.ContentSystemConfigurationService_ServiceDesc, service)
		conn.RegisterMatching(&contentv1.ContentArticleService_ServiceDesc, service)
		conn.RegisterMatching(&contentv1.ContentArticlePinService_ServiceDesc, service)
		conn.RegisterMatching(&contentv1.ContentArticlePinManagementService_ServiceDesc, service)
		conn.RegisterMatching(&contentv1.TCCArticlePinService_ServiceDesc, service)
		conn.RegisterMatching(&contentv1.ContentArticleSearchService_ServiceDesc, service)
		conn.RegisterMatching(&contentv1.ContentCommentService_ServiceDesc, service)
		conn.RegisterMatching(&contentv1.ContentDomainService_ServiceDesc, service)
		conn.RegisterMatching(&contentv1.OutboxService_ServiceDesc, service)
		conn.RegisterMatching(&contentv1.ContentPostscriptService_ServiceDesc, service)
		conn.RegisterMatching(&contentv1.ContentTagService_ServiceDesc, service)
		conn.RegisterMatching(&contentv1.ContentMoonbreezeService_ServiceDesc, service)
		conn.RegisterMatching(&contentv1.ContentStatisticsService_ServiceDesc, service)
	}
}
