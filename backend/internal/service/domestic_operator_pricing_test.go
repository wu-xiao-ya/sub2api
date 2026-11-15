//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestDomesticOperatorPricingOverridesDeepSeekPolicy(t *testing.T) {
	svc := newPricingServiceWithOverride(t, `{"deepseek-v4.1-flash":{"input_cost_per_token":0.000001,"output_cost_per_token":0.000004,"cache_read_input_token_cost":0.00000002}}`)
	data, _, err := svc.buildPricingData([]byte(`{"deepseek-v4.1-flash":{"input_cost_per_token":0.00000015,"output_cost_per_token":0.0000006}}`))
	require.NoError(t, err)
	svc.pricingData = data
	bs := NewBillingService(&config.Config{}, svc)
	pricing, err := bs.GetModelPricing("deepseek-v4.1-flash")
	require.NoError(t, err)
	require.Equal(t, 1e-6, pricing.InputPricePerToken)
	require.Equal(t, 4e-6, pricing.OutputPricePerToken)
	require.Equal(t, 2e-8, pricing.CacheReadPricePerToken)
	resolver := NewModelPricingResolver(nil, bs)
	for _, hour := range []int{2, 12} {
		cost, err := bs.CalculateCostUnified(CostInput{
			Ctx: context.Background(), Model: "deepseek-v4.1-flash",
			Tokens:         UsageTokens{InputTokens: 1000, OutputTokens: 1000, CacheReadTokens: 1000},
			RateMultiplier: 0.12, Resolver: resolver,
			PricingAt: time.Date(2026, 8, 24, hour, 0, 0, 0, time.UTC),
		})
		require.NoError(t, err)
		require.InDelta(t, 0.00502, cost.TotalCost, 1e-12)
		require.InDelta(t, 0.00502*0.12, cost.ActualCost, 1e-12)
	}
}

func TestDomesticOperatorPricingOverridesBuiltinKimi(t *testing.T) {
	svc := newPricingServiceWithOverride(t, `{"kimi-k3.1-pro":{"input_cost_per_token":0.000013,"output_cost_per_token":0.000068,"cache_read_input_token_cost":0.0000013,"cache_creation_input_token_cost":0.000013,"cache_creation_input_token_cost_above_1hr":0.000026}}`)
	data, _, err := svc.buildPricingData([]byte(`{"unrelated":{"input_cost_per_token":1}}`))
	require.NoError(t, err)
	require.Equal(t, 13e-6, data["kimi-k3.1-pro"].InputCostPerToken)
	require.Equal(t, 68e-6, data["kimi-k3.1-pro"].OutputCostPerToken)
	require.Equal(t, 26e-6, data["kimi-k3.1-pro"].CacheCreationInputTokenCostAbove1hr)
	require.True(t, data["kimi-k3.1-pro"].TokenPricesOverridden)
	require.NotNil(t, data["kimi-k3.1-pro-highspeed"])
}

func TestDomesticOperatorMetadataDoesNotOverrideVendorPolicy(t *testing.T) {
	svc := newPricingServiceWithOverride(t, `{"deepseek-v4.1-flash":{"mode":"chat"}}`)
	data, _, err := svc.buildPricingData([]byte(`{"deepseek-v4.1-flash":{"input_cost_per_token":1,"output_cost_per_token":2}}`))
	require.NoError(t, err)
	require.False(t, data["deepseek-v4.1-flash"].TokenPricesOverridden)
	svc.pricingData = data
	bs := NewBillingService(&config.Config{}, svc)
	pricing, err := bs.GetModelPricing("deepseek-v4.1-flash")
	require.NoError(t, err)
	require.Equal(t, deepseekFlashOffPeakInputPrice, pricing.InputPricePerToken)
}
