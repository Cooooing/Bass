package channel

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	contractrpc "notify/internal/biz/contract/rpc"

	"notify/internal/config"
	notifyenum "notify/internal/enum"
)

var _ contractrpc.LarkWebhookClient = (*LarkWebhookClient)(nil)

type LarkWebhookClient struct {
	conf       *config.Bootstrap
	httpClient *http.Client
}

type larkWebhookRequestBody struct {
	MsgType   string          `json:"msg_type"`
	Content   json.RawMessage `json:"content"`
	Timestamp string          `json:"timestamp,omitempty"`
	Sign      string          `json:"sign,omitempty"`
}

func NewLarkWebhookClient(
	conf *config.Bootstrap,
	httpClient *http.Client,
) *LarkWebhookClient {
	return &LarkWebhookClient{
		conf:       conf,
		httpClient: httpClient,
	}
}

func (c *LarkWebhookClient) SendLarkWebhook(ctx context.Context, req *contractrpc.LarkWebhookRequest) (result *contractrpc.LarkWebhookSendResult, err error) {
	if req == nil || req.Token == "" || req.RequestBody == "" {
		return &contractrpc.LarkWebhookSendResult{
			Status: notifyenum.NotificationChannelStatusFailed,
		}, nil
	}
	if c.httpClient == nil {
		return nil, errors.New("lark webhook client is not configured")
	}
	baseURL := "https://open.larksuite.com/open-apis/bot/v2/hook/"
	if c.conf != nil && c.conf.GetBusiness() != nil && c.conf.GetBusiness().GetLarkWebhook() != nil && c.conf.GetBusiness().GetLarkWebhook().GetBaseUrl() != "" {
		baseURL = c.conf.GetBusiness().GetLarkWebhook().GetBaseUrl()
	}
	requestBody := req.RequestBody
	if strings.TrimSpace(req.Secret) != "" {
		var err error
		requestBody, err = c.signLarkWebhookRequestBody(req.RequestBody, req.Secret, time.Now().Unix())
		if err != nil {
			return nil, err
		}
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(baseURL, "/")+"/"+req.Token, bytes.NewReader([]byte(requestBody)))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	reply, err := c.httpClient.Do(httpReq)
	if err != nil {
		return &contractrpc.LarkWebhookSendResult{
			Status:   notifyenum.NotificationChannelStatusUnknown,
			RespBody: new(fmt.Sprintf("send lark webhook: %v", err)),
		}, nil
	}
	defer func() {
		if closeErr := reply.Body.Close(); err == nil && closeErr != nil {
			err = fmt.Errorf("close lark webhook response body: %w", closeErr)
		}
	}()
	body, _ := io.ReadAll(reply.Body)
	status := notifyenum.NotificationChannelStatusSucceeded
	if reply.StatusCode < http.StatusOK || reply.StatusCode >= http.StatusMultipleChoices {
		status = notifyenum.NotificationChannelStatusFailed
	}
	return &contractrpc.LarkWebhookSendResult{
		Status:     status,
		HTTPStatus: new(reply.StatusCode),
		RespBody:   new(string(body)),
	}, nil
}

func (c *LarkWebhookClient) signLarkWebhookRequestBody(requestBody string, secret string, timestamp int64) (string, error) {
	payload := new(larkWebhookRequestBody)
	if err := json.Unmarshal([]byte(requestBody), payload); err != nil {
		return "", err
	}
	if strings.TrimSpace(payload.MsgType) == "" || len(payload.Content) == 0 {
		return "", errors.New("lark webhook request body must include msg_type and content")
	}
	sign, err := c.genLarkWebhookSign(secret, timestamp)
	if err != nil {
		return "", err
	}
	payload.Timestamp = strconv.FormatInt(timestamp, 10)
	payload.Sign = sign
	signedBody, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(signedBody), nil
}

func (c *LarkWebhookClient) genLarkWebhookSign(secret string, timestamp int64) (string, error) {
	stringToSign := strconv.FormatInt(timestamp, 10) + "\n" + secret
	h := hmac.New(sha256.New, []byte(stringToSign))
	if _, err := h.Write(nil); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(h.Sum(nil)), nil
}
