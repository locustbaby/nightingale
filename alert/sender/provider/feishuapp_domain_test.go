package provider

import (
	"context"
	"testing"

	"github.com/ccfos/nightingale/v6/models"
	"github.com/stretchr/testify/require"
)

// An app created on Lark must call open.larksuite.com; one created on Feishu (or with no domain set) keeps
// calling open.feishu.cn.
func TestFeishuAppNotify_UsesTheConfiguredDomain(t *testing.T) {
	feishu, feishuCalls := newCaptureServer(t, func(_ int, r capturedRequest) (int, string) {
		return 200, `{"code":0,"tenant_access_token":"t","data":{"message_id":"m"}}`
	})
	lark, larkCalls := newCaptureServer(t, func(_ int, r capturedRequest) (int, string) {
		return 200, `{"code":0,"tenant_access_token":"t","data":{"message_id":"m"}}`
	})
	localFeishuEndpoints(t, feishu.URL)
	oldToken, oldMessage := larkAppTokenURL, larkMessageAPIURL
	larkAppTokenURL, larkMessageAPIURL = lark.URL+"/token", lark.URL+"/message"
	t.Cleanup(func() { larkAppTokenURL, larkMessageAPIURL = oldToken, oldMessage })

	notify := func(domain string) error {
		req := &NotifyRequest{
			Config: &models.NotifyChannelConfig{RequestConfig: &models.RequestConfig{
				FeishuAppRequestConfig: &models.FeishuAppRequestConfig{AppID: "a", AppSecret: "s", Domain: domain},
			}},
			TplContent: map[string]interface{}{"content": "x"},
			ImGroupIDs: []string{"chat-1"},
			HttpClient: feishu.Client(),
		}
		return (&FeishuAppProvider{}).Notify(context.Background(), req).Err
	}

	require.NoError(t, notify(models.FeishuAppDomainLark))
	require.Len(t, larkCalls(), 2)
	require.Empty(t, feishuCalls())

	require.NoError(t, notify(""))
	require.NoError(t, notify(models.FeishuAppDomainFeishu))
	require.Len(t, feishuCalls(), 4)
	require.Len(t, larkCalls(), 2)
}

func TestFeishuAppCheck_RejectsAnUnknownDomain(t *testing.T) {
	cfg := &models.NotifyChannelConfig{RequestType: models.FeishuApp, RequestConfig: &models.RequestConfig{
		FeishuAppRequestConfig: &models.FeishuAppRequestConfig{AppID: "a", AppSecret: "s", Domain: "larksuite"},
	}}
	require.Error(t, (&FeishuAppProvider{}).Check(cfg))
	cfg.RequestConfig.FeishuAppRequestConfig.Domain = models.FeishuAppDomainLark
	require.NoError(t, (&FeishuAppProvider{}).Check(cfg))
}
