package rpc

import (
	"common/pkg/client/localrpc"
	userv1 "common/proto/gen/user/v1"

	"google.golang.org/grpc"
)

type UserClient struct {
	Account           userv1.AccountServiceClient
	Auth              userv1.AuthServiceClient
	RbacRole          userv1.RbacRoleServiceClient
	RbacPermission    userv1.RbacPermissionServiceClient
	RbacAPI           userv1.RbacAPIServiceClient
	RbacAuthorization userv1.RbacAuthorizationServiceClient
	Relation          userv1.RelationServiceClient
	Preferences       userv1.PreferencesServiceClient
	PrivacySetting    userv1.PrivacySettingServiceClient
	Location          userv1.LocationServiceClient
	Otp               userv1.OtpServiceClient
	Outbox            userv1.OutboxServiceClient
	Liveness          userv1.LivenessServiceClient
	TCCCheckin        userv1.TCCCheckinServiceClient
	TCCLivenessReward userv1.TCCLivenessRewardServiceClient
}

func NewUserClient(
	conn grpc.ClientConnInterface,
) *UserClient {
	return &UserClient{
		Account:           userv1.NewAccountServiceClient(conn),
		Auth:              userv1.NewAuthServiceClient(conn),
		RbacRole:          userv1.NewRbacRoleServiceClient(conn),
		RbacPermission:    userv1.NewRbacPermissionServiceClient(conn),
		RbacAPI:           userv1.NewRbacAPIServiceClient(conn),
		RbacAuthorization: userv1.NewRbacAuthorizationServiceClient(conn),
		Relation:          userv1.NewRelationServiceClient(conn),
		Preferences:       userv1.NewPreferencesServiceClient(conn),
		PrivacySetting:    userv1.NewPrivacySettingServiceClient(conn),
		Location:          userv1.NewLocationServiceClient(conn),
		Otp:               userv1.NewOtpServiceClient(conn),
		Outbox:            userv1.NewOutboxServiceClient(conn),
		Liveness:          userv1.NewLivenessServiceClient(conn),
		TCCCheckin:        userv1.NewTCCCheckinServiceClient(conn),
		TCCLivenessReward: userv1.NewTCCLivenessRewardServiceClient(conn),
	}
}

func MountUserServices[T any](conn *localrpc.Conn, services []T) {
	for _, service := range services {
		conn.RegisterMatching(&userv1.AuthService_ServiceDesc, service)
		conn.RegisterMatching(&userv1.AccountService_ServiceDesc, service)
		conn.RegisterMatching(&userv1.RbacRoleService_ServiceDesc, service)
		conn.RegisterMatching(&userv1.RbacPermissionService_ServiceDesc, service)
		conn.RegisterMatching(&userv1.RbacAPIService_ServiceDesc, service)
		conn.RegisterMatching(&userv1.RbacAuthorizationService_ServiceDesc, service)
		conn.RegisterMatching(&userv1.RelationService_ServiceDesc, service)
		conn.RegisterMatching(&userv1.PreferencesService_ServiceDesc, service)
		conn.RegisterMatching(&userv1.PrivacySettingService_ServiceDesc, service)
		conn.RegisterMatching(&userv1.LocationService_ServiceDesc, service)
		conn.RegisterMatching(&userv1.OtpService_ServiceDesc, service)
		conn.RegisterMatching(&userv1.OutboxService_ServiceDesc, service)
		conn.RegisterMatching(&userv1.LivenessService_ServiceDesc, service)
		conn.RegisterMatching(&userv1.TCCCheckinService_ServiceDesc, service)
		conn.RegisterMatching(&userv1.TCCLivenessRewardService_ServiceDesc, service)
	}
}
