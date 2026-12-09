package tencentcloud

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	ckafka "terraform-provider-tencentcloudenterprise/sdk/ckafka/v20190819"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
)

func TestCkafkaQuotaTotal(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		created   int64
		remaining int64
		want      int64
		wantErr   bool
	}{
		{name: "valid sum", created: 10, remaining: 40, want: 50},
		{name: "zero values", created: 0, remaining: 0, want: 0},
		{name: "negative created", created: -1, remaining: 10, wantErr: true},
		{name: "negative remaining", created: 10, remaining: -1, wantErr: true},
		{name: "overflow", created: math.MaxInt64, remaining: 1, wantErr: true},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ckafkaQuotaTotal(tt.created, tt.remaining)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ckafkaQuotaTotal(%d, %d) error = %v, wantErr %v", tt.created, tt.remaining, err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Fatalf("ckafkaQuotaTotal(%d, %d) = %d, want %d", tt.created, tt.remaining, got, tt.want)
			}
		})
	}
}

func TestCkafkaCapacityFromAttributes(t *testing.T) {
	t.Parallel()

	t.Run("valid response", func(t *testing.T) {
		t.Parallel()
		info := &ckafka.InstanceAttributesResponse{
			Bandwidth:           helper.Int64(320), // Mbps -> 40 MB/s
			DiskSize:            helper.Int64(500),
			CreatedTopics:       helper.Int64(10),
			RemainderTopics:     helper.Int64(90),
			CreatedPartitions:   helper.Int64(20),
			RemainderPartitions: helper.Int64(780),
		}
		got, err := ckafkaCapacityFromAttributes(info)
		if err != nil {
			t.Fatalf("ckafkaCapacityFromAttributes() error = %v", err)
		}
		want := ckafkaCapacity{Bandwidth: 40, DiskSize: 500, Topic: 100, Partition: 800}
		if got != want {
			t.Fatalf("ckafkaCapacityFromAttributes() = %+v, want %+v", got, want)
		}
	})

	t.Run("nil response", func(t *testing.T) {
		t.Parallel()
		if _, err := ckafkaCapacityFromAttributes(nil); err == nil {
			t.Fatal("expected error for nil response")
		}
	})

	t.Run("bandwidth not multiple of 8", func(t *testing.T) {
		t.Parallel()
		info := &ckafka.InstanceAttributesResponse{
			Bandwidth:           helper.Int64(100),
			DiskSize:            helper.Int64(500),
			CreatedTopics:       helper.Int64(1),
			RemainderTopics:     helper.Int64(1),
			CreatedPartitions:   helper.Int64(1),
			RemainderPartitions: helper.Int64(1),
		}
		if _, err := ckafkaCapacityFromAttributes(info); err == nil {
			t.Fatal("expected error for bandwidth not divisible by 8")
		}
	})

	t.Run("missing quota fields", func(t *testing.T) {
		t.Parallel()
		info := &ckafka.InstanceAttributesResponse{
			Bandwidth: helper.Int64(320),
			DiskSize:  helper.Int64(500),
		}
		if _, err := ckafkaCapacityFromAttributes(info); err == nil {
			t.Fatal("expected error when quota fields are missing")
		}
	})
}

func TestCkafkaCapacityConverged(t *testing.T) {
	t.Parallel()

	target := ckafkaCapacity{Bandwidth: 80, DiskSize: 1000, Topic: 100, Partition: 800}
	tests := []struct {
		name     string
		observed ckafkaCapacity
		want     bool
	}{
		{name: "exact match", observed: ckafkaCapacity{Bandwidth: 80, DiskSize: 1000, Topic: 100, Partition: 800}, want: true},
		{name: "higher backend topic and partition accepted", observed: ckafkaCapacity{Bandwidth: 80, DiskSize: 1000, Topic: 200, Partition: 1600}, want: true},
		{name: "lower topic rejected", observed: ckafkaCapacity{Bandwidth: 80, DiskSize: 1000, Topic: 99, Partition: 800}, want: false},
		{name: "lower partition rejected", observed: ckafkaCapacity{Bandwidth: 80, DiskSize: 1000, Topic: 100, Partition: 799}, want: false},
		{name: "bandwidth mismatch rejected", observed: ckafkaCapacity{Bandwidth: 40, DiskSize: 1000, Topic: 100, Partition: 800}, want: false},
		{name: "disk mismatch rejected", observed: ckafkaCapacity{Bandwidth: 80, DiskSize: 500, Topic: 100, Partition: 800}, want: false},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := ckafkaCapacityConverged(tt.observed, target); got != tt.want {
				t.Fatalf("ckafkaCapacityConverged(%+v, %+v) = %v, want %v", tt.observed, target, got, tt.want)
			}
		})
	}
}

func TestBuildCkafkaHourModifyRequest(t *testing.T) {
	t.Parallel()

	d := schema.TestResourceDataRaw(t, resourceTencentCloudCkafkaInstance().Schema, map[string]interface{}{
		"instance_name": "test-kafka",
		"zone_id":       100001,
		"vpc_id":        "vpc-123",
		"subnet_id":     "subnet-456",
		"band_width":    80,
		"disk_size":     1000,
		"region_id":     1,
		"region_name":   "ap-beijing",
		"pid":           CkafkaProfessionPid,
		"goods_num":     1,
		"product_info": []interface{}{
			map[string]interface{}{"name": "Region", "value": "beijing"},
		},
	})
	d.SetId("ckafka-abc123")

	oldCfg := map[string]interface{}{"bandWidth": 320, "diskSize": 500, "oldItem": "keep"}
	newCfg := map[string]interface{}{"bandWidth": 640, "diskSize": 1000, "newItem": "keep"}
	target := ckafkaCapacity{Bandwidth: 80, DiskSize: 1000, Topic: 200, Partition: 1200}

	req, err := buildCkafkaHourModifyRequest(d, oldCfg, newCfg, target)
	if err != nil {
		t.Fatalf("buildCkafkaHourModifyRequest() error = %v", err)
	}
	if req.InstanceId == nil || *req.InstanceId != "ckafka-abc123" {
		t.Fatalf("InstanceId = %v, want ckafka-abc123", req.InstanceId)
	}
	if req.GoodsInfo == nil || *req.GoodsInfo.PayMode != 0 || *req.GoodsInfo.GoodsNum != 1 || *req.GoodsInfo.RegionId != 1 || *req.GoodsInfo.ZoneId != 100001 || *req.GoodsInfo.Type != CKafkaProductCode {
		t.Fatalf("unexpected GoodsInfo: %+v", req.GoodsInfo)
	}

	var detail map[string]interface{}
	if err := json.Unmarshal([]byte(*req.GoodsInfo.GoodsDetail), &detail); err != nil {
		t.Fatalf("unmarshal GoodsDetail: %v", err)
	}
	oldOut := detail["oldConfig"].(map[string]interface{})
	newOut := detail["newConfig"].(map[string]interface{})
	if oldOut["bandWidth"].(float64) != 640 || newOut["bandWidth"].(float64) != 640 {
		t.Fatalf("expected bandWidth=640 (Mbps) in both configs, got old=%v new=%v", oldOut["bandWidth"], newOut["bandWidth"])
	}
	if oldOut["diskSize"].(float64) != 1000 || oldOut["topic"].(float64) != 200 || oldOut["partition"].(float64) != 1200 {
		t.Fatalf("unexpected oldConfig fields: %+v", oldOut)
	}
	if newOut["vpcId"] != "vpc-123" || newOut["subnetId"] != "subnet-456" {
		t.Fatalf("expected vpcId/subnetId in newConfig, got %+v", newOut)
	}

	if _, err := buildCkafkaHourModifyRequest(d, oldCfg, newCfg, ckafkaCapacity{Bandwidth: 0, DiskSize: 1000}); err == nil {
		t.Fatal("expected error for zero target bandwidth")
	}
}

func TestExtractCkafkaModifyFlowId(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		resp *ckafka.HourModifyResponse
		want int64
	}{
		{name: "nil response", resp: nil, want: 0},
		{name: "nil inner response", resp: &ckafka.HourModifyResponse{}, want: 0},
		{
			name: "empty result",
			resp: &ckafka.HourModifyResponse{Response: &struct {
				Result    *ckafka.TradeCreateResponse `json:"Result,omitempty" name:"Result"`
				RequestId *string                     `json:"RequestId,omitempty" name:"RequestId"`
			}{Result: &ckafka.TradeCreateResponse{}}},
			want: 0,
		},
		{
			name: "valid flow id",
			resp: &ckafka.HourModifyResponse{Response: &struct {
				Result    *ckafka.TradeCreateResponse `json:"Result,omitempty" name:"Result"`
				RequestId *string                     `json:"RequestId,omitempty" name:"RequestId"`
			}{Result: &ckafka.TradeCreateResponse{FlowId: helper.String("112")}}},
			want: 112,
		},
		{
			name: "whitespace padded flow id",
			resp: &ckafka.HourModifyResponse{Response: &struct {
				Result    *ckafka.TradeCreateResponse `json:"Result,omitempty" name:"Result"`
				RequestId *string                     `json:"RequestId,omitempty" name:"RequestId"`
			}{Result: &ckafka.TradeCreateResponse{FlowId: helper.String(" 42 ")}}},
			want: 42,
		},
		{
			name: "fallback to FlowIds",
			resp: &ckafka.HourModifyResponse{Response: &struct {
				Result    *ckafka.TradeCreateResponse `json:"Result,omitempty" name:"Result"`
				RequestId *string                     `json:"RequestId,omitempty" name:"RequestId"`
			}{Result: &ckafka.TradeCreateResponse{FlowIds: []*string{helper.String("0"), helper.String("88")}}}},
			want: 88,
		},
		{
			name: "zero flow id",
			resp: &ckafka.HourModifyResponse{Response: &struct {
				Result    *ckafka.TradeCreateResponse `json:"Result,omitempty" name:"Result"`
				RequestId *string                     `json:"RequestId,omitempty" name:"RequestId"`
			}{Result: &ckafka.TradeCreateResponse{FlowId: helper.String("0")}}},
			want: 0,
		},
		{
			name: "negative flow id",
			resp: &ckafka.HourModifyResponse{Response: &struct {
				Result    *ckafka.TradeCreateResponse `json:"Result,omitempty" name:"Result"`
				RequestId *string                     `json:"RequestId,omitempty" name:"RequestId"`
			}{Result: &ckafka.TradeCreateResponse{FlowId: helper.String("-5")}}},
			want: 0,
		},
		{
			name: "non-numeric flow id",
			resp: &ckafka.HourModifyResponse{Response: &struct {
				Result    *ckafka.TradeCreateResponse `json:"Result,omitempty" name:"Result"`
				RequestId *string                     `json:"RequestId,omitempty" name:"RequestId"`
			}{Result: &ckafka.TradeCreateResponse{FlowId: helper.String("abc")}}},
			want: 0,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := extractCkafkaModifyFlowId(tt.resp); got != tt.want {
				t.Fatalf("extractCkafkaModifyFlowId() = %d, want %d", got, tt.want)
			}
		})
	}
}
