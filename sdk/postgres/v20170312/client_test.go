package v20170312

import (
	"encoding/json"
	"testing"

	"terraform-provider-tencentcloudenterprise/sdk/common"
	"terraform-provider-tencentcloudenterprise/sdk/common/profile"
)

func strPtr(s string) *string    { return &s }
func uint64Ptr(v uint64) *uint64 { return &v }
func float64Ptr(v float64) *float64 {
	return &v
}

func TestPostgresClientAndModels(t *testing.T) {
	cred := common.NewCredential("test-secret-id", "test-secret-key")
	cpf := profile.NewClientProfile()
	client, err := NewClient(cred, "ap-beijing", cpf)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	if client.GetRegion() != "ap-beijing" {
		t.Fatalf("expected region ap-beijing, got %s", client.GetRegion())
	}

	createReq := NewCreateInstancesRequest()
	if createReq.GetService() != "postgres" || createReq.GetVersion() != APIVersion || createReq.GetAction() != "CreateInstances" {
		t.Fatalf("unexpected api info: service=%s version=%s action=%s", createReq.GetService(), createReq.GetVersion(), createReq.GetAction())
	}
	createReq.StorageType = strPtr("CLOUD_TCS")
	createReq.PlatformProjectId = strPtr("pr-test123")
	createReq.DBMajorVersion = strPtr("15")
	createReq.Zone = strPtr("ap-beijing-1")
	createReq.SpecCode = strPtr("pg.x1.medium2")
	createReq.Storage = uint64Ptr(20)
	createReq.InstanceCount = uint64Ptr(1)
	createReq.Period = uint64Ptr(1)
	createReq.Charset = strPtr("UTF8")
	createReq.AdminName = strPtr("root")
	createReq.AdminPassword = strPtr("Example@123456")

	var createMap map[string]interface{}
	if err := json.Unmarshal([]byte(createReq.ToJsonString()), &createMap); err != nil {
		t.Fatalf("unmarshal CreateInstancesRequest failed: %v", err)
	}
	if createMap["StorageType"] != "CLOUD_TCS" {
		t.Errorf("expected StorageType=CLOUD_TCS, got %v", createMap["StorageType"])
	}
	if createMap["PlatformProjectId"] != "pr-test123" {
		t.Errorf("expected PlatformProjectId=pr-test123, got %v", createMap["PlatformProjectId"])
	}
	if createMap["DBMajorVersion"] != "15" {
		t.Errorf("expected DBMajorVersion=15, got %v", createMap["DBMajorVersion"])
	}

	specReq := NewModifyDBInstanceSpecRequest()
	specReq.DBInstanceId = strPtr("postgres-abc123")
	specReq.Memory = uint64Ptr(4)
	specReq.Storage = uint64Ptr(40)
	specReq.CpuCores = float64Ptr(2.5)
	var specMap map[string]interface{}
	if err := json.Unmarshal([]byte(specReq.ToJsonString()), &specMap); err != nil {
		t.Fatalf("unmarshal ModifyDBInstanceSpecRequest failed: %v", err)
	}
	if specMap["CpuCores"] != float64(2.5) {
		t.Errorf("expected CpuCores=2.5, got %v", specMap["CpuCores"])
	}
	if specMap["Memory"] != float64(4) || specMap["Storage"] != float64(40) {
		t.Errorf("unexpected Memory/Storage: %v / %v", specMap["Memory"], specMap["Storage"])
	}

	rawResp := `{
		"Response": {
			"TotalCount": 1,
			"DBInstanceSet": [{
				"DBInstanceId": "postgres-abc123",
				"DBInstanceName": "tf-pg",
				"DBInstanceStorageType": "CLOUD_TCS",
				"PlatformProjectId": "pr-test123",
				"DeletionProtection": true,
				"DBNodeSet": [{"Role": "Primary", "Zone": "ap-beijing-1"}]
			}],
			"RequestId": "req-1"
		}
	}`
	resp := NewDescribeDBInstancesResponse()
	if err := resp.FromJsonString(rawResp); err != nil {
		t.Fatalf("FromJsonString failed: %v", err)
	}
	if resp.Response == nil || len(resp.Response.DBInstanceSet) != 1 {
		t.Fatalf("expected 1 DBInstance, got %+v", resp.Response)
	}
	inst := resp.Response.DBInstanceSet[0]
	if inst.DBInstanceStorageType == nil || *inst.DBInstanceStorageType != "CLOUD_TCS" {
		t.Errorf("expected DBInstanceStorageType=CLOUD_TCS, got %v", inst.DBInstanceStorageType)
	}
	if inst.PlatformProjectId == nil || *inst.PlatformProjectId != "pr-test123" {
		t.Errorf("expected PlatformProjectId=pr-test123, got %v", inst.PlatformProjectId)
	}
	if inst.DeletionProtection == nil || !*inst.DeletionProtection {
		t.Errorf("expected DeletionProtection=true, got %v", inst.DeletionProtection)
	}
	if len(inst.DBNodeSet) != 1 || inst.DBNodeSet[0].Role == nil || *inst.DBNodeSet[0].Role != "Primary" {
		t.Errorf("unexpected DBNodeSet: %+v", inst.DBNodeSet)
	}
}
