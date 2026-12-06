package service

import "net/http"

func (s *OpenAIGatewayService) SetPluginManager(manager *PluginManager) {
	s.pluginManager = manager
}

// doOpenAIUpstream 只在 OpenAI OAuth 能力绑定已启用时把真实请求交给插件。
// 插件返回标准 http.Response，响应解析、错误映射、SSE 和计费仍由现有核心链处理。
func (s *OpenAIGatewayService) doOpenAIUpstream(request *http.Request, proxyURL string, account *Account) (*http.Response, error) {
	response, _, err := s.doOpenAIUpstreamAttempt(request, proxyURL, account)
	return response, err
}

// doOpenAIUpstreamAttempt returns the request handed to the transport so a
// caller considering a retry can check that attempt's body replayability.
func (s *OpenAIGatewayService) doOpenAIUpstreamAttempt(request *http.Request, proxyURL string, account *Account) (*http.Response, *http.Request, error) {
	if account != nil && account.Type == AccountTypePlugin {
		if s.pluginManager == nil {
			return nil, request, &PluginTransportError{Code: "plugin_unavailable", Message: "provider plugin manager unavailable", NoReplay: true}
		}
		response, err := s.pluginManager.RoundTripProvider(request.Context(), request, proxyURL, account)
		return response, request, err
	}
	if s.pluginManager != nil {
		response, handled, err := s.pluginManager.RoundTripOpenAIOAuth(request.Context(), request, proxyURL, account)
		if handled {
			return response, request, err
		}
	}
	request = WithAccountOutbound(request, account, proxyURL)
	response, err := s.httpUpstream.Do(request, proxyURL, account.ID, account.Concurrency)
	return response, request, err
}

// doOpenAIAccountTestUpstream 让 OpenAI OAuth 账号测试与真实转发使用同一插件路径。
// API Key 和未命中插件的账号保持各自原有的 HTTPUpstream 行为。
func (s *AccountTestService) doOpenAIAccountTestUpstream(
	request *http.Request,
	proxyURL string,
	account *Account,
	useTLSFallback bool,
) (*http.Response, error) {
	if account != nil && account.Type == AccountTypePlugin {
		if s.pluginManager == nil {
			return nil, &PluginTransportError{Code: "plugin_unavailable", Message: "provider plugin manager unavailable", NoReplay: true}
		}
		return s.pluginManager.RoundTripProvider(request.Context(), request, proxyURL, account)
	}
	if s.pluginManager != nil {
		response, handled, err := s.pluginManager.RoundTripOpenAIOAuth(request.Context(), request, proxyURL, account)
		if handled {
			return response, err
		}
	}
	if useTLSFallback {
		return s.httpUpstream.DoWithTLS(WithAccountOutbound(request,

			account, proxyURL), proxyURL,
			account.ID,
			account.Concurrency,
			s.tlsFPProfileService.ResolveTLSProfile(account),
		)
	}
	return s.httpUpstream.Do(WithAccountOutbound(request, account, proxyURL), proxyURL, account.ID, account.Concurrency)
}
