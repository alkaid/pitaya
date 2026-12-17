package metrics

import (
	"testing"

	"github.com/alkaid/pitaya/v2/metrics/models"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestPrometheusReporterResponseTimeMetrics 校验内置耗时指标的导出形态：
// handler 与 RPC 调用方拆成两个指标且都不带 type 标签，RPC 未配置分位数时只导出 _sum/_count。
// registerMetrics 会注册到全局 registry，本包内只允许这一个测试调用它。
func TestPrometheusReporterResponseTimeMetrics(t *testing.T) {
	reporter := &PrometheusReporter{
		serverType:          "gate",
		countReportersMap:   make(map[string]*prometheus.CounterVec),
		summaryReportersMap: make(map[string]*prometheus.SummaryVec),
		gaugeReportersMap:   make(map[string]*prometheus.GaugeVec),
	}
	reporter.registerMetrics(map[string]string{}, map[string]string{}, nil, &models.CustomMetricsSpec{})

	tags := func() map[string]string {
		return map[string]string{"route": "room.ddz.outcard", "status": "ok", "code": "200"}
	}
	require.NoError(t, reporter.ReportSummary(ResponseTime, tags(), 1000))
	require.NoError(t, reporter.ReportSummary(RPCClientResponseTime, tags(), 1000))

	families, err := prometheus.DefaultGatherer.Gather()
	require.NoError(t, err)
	summaries := map[string]*dto.Metric{}
	for _, family := range families {
		if family.GetType() == dto.MetricType_SUMMARY && len(family.GetMetric()) > 0 {
			summaries[family.GetName()] = family.GetMetric()[0]
		}
	}

	handler := summaries["pitaya_handler_response_time_ns"]
	require.NotNil(t, handler)
	assert.Len(t, handler.GetSummary().GetQuantile(), 3)
	assert.NotContains(t, labelNames(handler), "type")

	rpc := summaries["pitaya_rpc_client_response_time_ns"]
	require.NotNil(t, rpc)
	assert.Empty(t, rpc.GetSummary().GetQuantile())
	assert.Equal(t, uint64(1), rpc.GetSummary().GetSampleCount())
	assert.NotContains(t, labelNames(rpc), "type")
}

func labelNames(metric *dto.Metric) []string {
	names := make([]string, 0, len(metric.GetLabel()))
	for _, label := range metric.GetLabel() {
		names = append(names, label.GetName())
	}
	return names
}
