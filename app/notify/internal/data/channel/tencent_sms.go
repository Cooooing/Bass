package channel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	contractrpc "notify/internal/biz/contract/rpc"

	"notify/internal/config"
	notifyenum "notify/internal/enum"

	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	tencenterrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	sms "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/sms/v20210111"
)

var _ contractrpc.TencentSMSClient = (*TencentSMSClient)(nil)

type TencentSMSClient struct {
	conf   *config.Bootstrap
	client *sms.Client
}

func NewTencentSMSClient(
	conf *config.Bootstrap,
) (*TencentSMSClient, error) {
	if conf == nil || conf.GetBusiness() == nil || conf.GetBusiness().GetSms() == nil || !conf.GetBusiness().GetSms().GetEnable() {
		return &TencentSMSClient{
			conf: conf,
		}, nil
	}

	if conf.GetBusiness().GetSms().GetTencent() == nil {
		return nil, errors.New("tencent sms config is required")
	}
	tencentConf := conf.GetBusiness().GetSms().GetTencent()
	credential := common.NewCredential(tencentConf.GetSecretId(), tencentConf.GetSecretKey())
	clientProfile := profile.NewClientProfile()
	clientProfile.HttpProfile.ReqMethod = "POST"
	clientProfile.HttpProfile.ReqTimeout = 10
	clientProfile.HttpProfile.Endpoint = "sms.tencentcloudapi.com"
	clientProfile.SignMethod = "HmacSHA1"

	region := tencentConf.GetDiyu()
	if region == "" {
		region = "ap-beijing"
	}
	client, err := sms.NewClient(credential, region, clientProfile)
	if err != nil {
		return nil, err
	}
	return &TencentSMSClient{
		conf:   conf,
		client: client,
	}, nil
}

func (c *TencentSMSClient) SendTencentSMS(ctx context.Context, req *contractrpc.TencentSMSRequest) (*contractrpc.TencentSMSSendResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req == nil || req.Phone == "" {
		return &contractrpc.TencentSMSSendResult{
			Status: notifyenum.NotificationChannelStatusFailed,
		}, nil
	}
	if c.conf == nil || c.conf.GetBusiness() == nil || c.conf.GetBusiness().GetSms() == nil || !c.conf.GetBusiness().GetSms().GetEnable() {
		return &contractrpc.TencentSMSSendResult{
			Status:       notifyenum.NotificationChannelStatusSucceeded,
			ProviderResp: new("sms channel disabled, skipped provider call"),
		}, nil
	}
	if c.conf.GetBusiness().GetSms().GetTencent() == nil || c.client == nil {
		return nil, errors.New("tencent sms config is required")
	}
	if req.ProviderTemplateID == "" {
		return &contractrpc.TencentSMSSendResult{
			Status: notifyenum.NotificationChannelStatusFailed,
		}, nil
	}
	request := sms.NewSendSmsRequest()
	request.SmsSdkAppId = &req.SMSSDKAppID
	request.SignName = &req.SignName
	request.TemplateId = &req.ProviderTemplateID
	request.TemplateParamSet = common.StringPtrs(req.TemplateParams)
	request.PhoneNumberSet = common.StringPtrs([]string{req.Phone})

	resp, err := c.client.SendSms(request)
	if err != nil {
		if sdkErr, ok := errors.AsType[*tencenterrors.TencentCloudSDKError](err); ok {
			return &contractrpc.TencentSMSSendResult{
				Status:            notifyenum.NotificationChannelStatusFailed,
				ProviderRequestID: new(sdkErr.GetRequestId()),
				ProviderCode:      new(sdkErr.GetCode()),
				ProviderMessage:   new(sdkErr.GetMessage()),
			}, nil
		}
		return &contractrpc.TencentSMSSendResult{
			Status:          notifyenum.NotificationChannelStatusUnknown,
			ProviderMessage: new(fmt.Sprintf("send tencent sms: %v", err)),
		}, nil
	}
	reply, err := json.Marshal(resp.Response)
	if err != nil {
		return nil, fmt.Errorf("marshal tencent sms response: %w", err)
	}
	requestID := ""
	if resp.Response != nil && resp.Response.RequestId != nil {
		requestID = *resp.Response.RequestId
	}
	return &contractrpc.TencentSMSSendResult{
		Status:            notifyenum.NotificationChannelStatusSucceeded,
		ProviderRequestID: new(requestID),
		ProviderResp:      new(string(reply)),
	}, nil
}
