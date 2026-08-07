package service

import "testing"

func TestValidateWechatStartupConfigMatrix(t *testing.T) {
	tests := []struct {
		name       string
		appID      string
		appSecret  string
		token      string
		aesKey     string
		llmEnabled bool
		baseURL    string
		apiKey     string
		model      string
		timeoutMS  int
		wantError  bool
	}{
		{name: "all disabled", timeoutMS: 3500},
		{name: "one app credential", appID: "app", wantError: true},
		{name: "whitespace credentials", appID: " ", appSecret: " ", timeoutMS: 3500, wantError: true},
		{name: "padded credential", appID: " app", appSecret: "secret", timeoutMS: 3500, wantError: true},
		{name: "whitespace aes key", aesKey: " ", timeoutMS: 3500, wantError: true},
		{name: "padded aes key", appID: "app", appSecret: "secret", token: "token", aesKey: " aes-key", timeoutMS: 3500, wantError: true},
		{name: "trailing padded aes key", appID: "app", appSecret: "secret", token: "token", aesKey: "aes-key ", timeoutMS: 3500, wantError: true},
		{name: "wechat without callback", appID: "app", appSecret: "secret", timeoutMS: 3500},
		{name: "static callback", appID: "app", appSecret: "secret", token: "token", timeoutMS: 3500},
		{name: "llm callback", appID: "app", appSecret: "secret", token: "token", llmEnabled: true, baseURL: "https://provider.example/v1", apiKey: "key", model: "model", timeoutMS: 3500},
		{name: "llm without app", llmEnabled: true, baseURL: "https://provider.example/v1", apiKey: "key", model: "model", timeoutMS: 3500, wantError: true},
		{name: "llm without callback token", appID: "app", appSecret: "secret", llmEnabled: true, baseURL: "https://provider.example/v1", apiKey: "key", model: "model", timeoutMS: 3500, wantError: true},
		{name: "llm incomplete provider", appID: "app", appSecret: "secret", token: "token", llmEnabled: true, model: "model", timeoutMS: 3500, wantError: true},
		{name: "llm padded provider", appID: "app", appSecret: "secret", token: "token", llmEnabled: true, baseURL: " https://provider.example/v1", apiKey: "key", model: "model", timeoutMS: 3500, wantError: true},
		{name: "llm timeout too high", appID: "app", appSecret: "secret", token: "token", llmEnabled: true, baseURL: "https://provider.example/v1", apiKey: "key", model: "model", timeoutMS: 4001, wantError: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			oldAppID, oldSecret := wechatOfficialAppID, wechatOfficialAppSecret
			oldToken, oldAESKey, oldEnabled := wechatCallbackToken, wechatCallbackAESKey, wechatLLMEnabled
			oldBaseURL, oldAPIKey := wechatLLMBaseURL, wechatLLMAPIKey
			oldModel, oldTimeout := wechatLLMModelName, wechatLLMTimeoutMS
			t.Cleanup(func() {
				wechatOfficialAppID, wechatOfficialAppSecret = oldAppID, oldSecret
				wechatCallbackToken, wechatCallbackAESKey, wechatLLMEnabled = oldToken, oldAESKey, oldEnabled
				wechatLLMBaseURL, wechatLLMAPIKey = oldBaseURL, oldAPIKey
				wechatLLMModelName, wechatLLMTimeoutMS = oldModel, oldTimeout
			})

			wechatOfficialAppID = test.appID
			wechatOfficialAppSecret = test.appSecret
			wechatCallbackToken = test.token
			wechatCallbackAESKey = test.aesKey
			wechatLLMEnabled = test.llmEnabled
			wechatLLMBaseURL = test.baseURL
			wechatLLMAPIKey = test.apiKey
			wechatLLMModelName = test.model
			wechatLLMTimeoutMS = test.timeoutMS

			err := validateWechatStartupConfig()
			if test.wantError {
				if err == nil {
					t.Fatal("expected configuration error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected configuration error: %v", err)
			}
		})
	}
}
