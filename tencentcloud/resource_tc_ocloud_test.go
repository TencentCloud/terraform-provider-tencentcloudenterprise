package tencentcloud

import (
	"encoding/json"
	"strings"
	"testing"

	infrastore "terraform-provider-tencentcloudenterprise/sdk/infrastore/v20200630"
	ocloudcbs "terraform-provider-tencentcloudenterprise/sdk/ocloud/cbs/v20170312"
	"terraform-provider-tencentcloudenterprise/tencentcloud/connectivity"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
)

func TestOcloudResourcesAndDataSourcesRegistration(t *testing.T) {
	p := Provider()
	if err := p.InternalValidate(); err != nil {
		t.Fatalf("Provider().InternalValidate() failed: %v", err)
	}

	expectedResources := []string{
		// Ocloud CAM (7)
		"tencentcloudenterprise_ocloud_cam_user",
		"tencentcloudenterprise_ocloud_cam_group",
		"tencentcloudenterprise_ocloud_cam_group_membership",
		"tencentcloudenterprise_ocloud_cam_policy",
		"tencentcloudenterprise_ocloud_cam_user_policy_attachment",
		"tencentcloudenterprise_ocloud_cam_group_policy_attachment",
		"tencentcloudenterprise_ocloud_cam_user_product_menus",
		// Ocloud CWhistle (5)
		"tencentcloudenterprise_ocloud_cwhistle_rule_group",
		"tencentcloudenterprise_ocloud_cwhistle_template",
		"tencentcloudenterprise_ocloud_cwhistle_silence",
		"tencentcloudenterprise_ocloud_cwhistle_route",
		"tencentcloudenterprise_ocloud_cwhistle_notice_content_template",
		// Ocloud CBS (3)
		"tencentcloudenterprise_ocloud_cbs_storage",
		"tencentcloudenterprise_ocloud_cbs_storage_attachment",
		"tencentcloudenterprise_ocloud_cbs_snapshot",
		// Ocloud CVM (1)
		"tencentcloudenterprise_ocloud_cvm_instance",
	}
	for _, name := range expectedResources {
		if _, ok := p.ResourcesMap[name]; !ok {
			t.Errorf("resource %q not registered in ResourcesMap", name)
		}
	}

	expectedDataSources := []string{
		// Ocloud CAM (3)
		"tencentcloudenterprise_ocloud_cam_users",
		"tencentcloudenterprise_ocloud_cam_groups",
		"tencentcloudenterprise_ocloud_cam_policies",
		// Ocloud CWhistle (5)
		"tencentcloudenterprise_ocloud_cwhistle_rule_groups",
		"tencentcloudenterprise_ocloud_cwhistle_templates",
		"tencentcloudenterprise_ocloud_cwhistle_silences",
		"tencentcloudenterprise_ocloud_cwhistle_routes",
		"tencentcloudenterprise_ocloud_cwhistle_notice_content_templates",
		// Ocloud CBS (3)
		"tencentcloudenterprise_ocloud_cbs_storages",
		"tencentcloudenterprise_ocloud_cbs_storage_pool_groups",
		"tencentcloudenterprise_ocloud_cbs_snapshots",
		// Ocloud CVM (3)
		"tencentcloudenterprise_ocloud_cvm_instances",
		"tencentcloudenterprise_ocloud_cvm_images",
		"tencentcloudenterprise_ocloud_cvm_hosts",
	}
	for _, name := range expectedDataSources {
		if _, ok := p.DataSourcesMap[name]; !ok {
			t.Errorf("data source %q not registered in DataSourcesMap", name)
		}
	}

	// Ensure legacy/ambiguous names are removed
	removedNames := []string{
		"tencentcloudenterprise_cam_user_product_menus",
		"tencentcloudenterprise_tcenter_user",
		"tencentcloudenterprise_tcenter_user_group",
		"tencentcloudenterprise_tcenter_user_group_membership",
		"tencentcloudenterprise_tcenter_policy",
		"tencentcloudenterprise_tcenter_user_policy_attachment",
		"tencentcloudenterprise_tcenter_user_group_policy_attachment",
		"tencentcloudenterprise_tcenter_user_product_menus",
		"tencentcloudenterprise_tcenter_users",
		"tencentcloudenterprise_tcenter_user_groups",
		"tencentcloudenterprise_tcenter_policies",
		"tencentcloudenterprise_ocloud_alarm_rule_group",
		"tencentcloudenterprise_ocloud_alarm_rule_group_template",
		"tencentcloudenterprise_ocloud_alarm_template",
		"tencentcloudenterprise_ocloud_alarm_silence",
		"tencentcloudenterprise_ocloud_alarm_route",
		"tencentcloudenterprise_ocloud_alarm_notice_content_template",
		"tencentcloudenterprise_ocloud_alarm_rule_groups",
		"tencentcloudenterprise_ocloud_alarm_rule_group_templates",
		"tencentcloudenterprise_ocloud_alarm_templates",
		"tencentcloudenterprise_ocloud_alarm_silences",
		"tencentcloudenterprise_ocloud_alarm_routes",
		"tencentcloudenterprise_ocloud_alarm_notice_content_templates",
		"tencentcloudenterprise_osp_alarm_rule_group",
		"tencentcloudenterprise_osp_alarm_rule_group_template",
		"tencentcloudenterprise_osp_alarm_template",
		"tencentcloudenterprise_osp_alarm_silence",
		"tencentcloudenterprise_osp_alarm_route",
		"tencentcloudenterprise_osp_alarm_notice_content_template",
		"tencentcloudenterprise_osp_alarm_rule_groups",
		"tencentcloudenterprise_osp_alarm_rule_group_templates",
		"tencentcloudenterprise_osp_alarm_templates",
		"tencentcloudenterprise_osp_alarm_silences",
		"tencentcloudenterprise_osp_alarm_routes",
		"tencentcloudenterprise_osp_alarm_notice_content_templates",
		"tencentcloudenterprise_infrastore_rule_group",
		"tencentcloudenterprise_infrastore_rule_group_template",
		"tencentcloudenterprise_infrastore_template",
		"tencentcloudenterprise_infrastore_silence",
		"tencentcloudenterprise_infrastore_route",
		"tencentcloudenterprise_infrastore_notification_template_group",
		"tencentcloudenterprise_infrastore_notice_content_template",
		"tencentcloudenterprise_infrastore_rule_groups",
		"tencentcloudenterprise_infrastore_rule_group_templates",
		"tencentcloudenterprise_infrastore_templates",
		"tencentcloudenterprise_infrastore_silences",
		"tencentcloudenterprise_infrastore_routes",
		"tencentcloudenterprise_infrastore_notice_content_templates",
	}
	for _, name := range removedNames {
		if _, ok := p.ResourcesMap[name]; ok {
			t.Errorf("legacy resource %q should not be registered", name)
		}
		if _, ok := p.DataSourcesMap[name]; ok {
			t.Errorf("legacy data source %q should not be registered", name)
		}
	}

	// Ensure ocloud_cam_user does not expose tenant-only tags attribute
	if _, ok := p.ResourcesMap["tencentcloudenterprise_ocloud_cam_user"].Schema["tags"]; ok {
		t.Errorf("tencentcloudenterprise_ocloud_cam_user should not expose tenant-only tags field")
	}
}

func TestValidateOcloudDomain(t *testing.T) {
	if err := validateOcloudDomain("api3.tce.example.com", "tencentcloudenterprise_ocloud_cam_user"); err == nil {
		t.Fatalf("expected api3 tenant domain to be rejected")
	} else if !strings.Contains(err.Error(), "yunapi3") {
		t.Fatalf("expected error hint to mention yunapi3, got: %v", err)
	}

	if err := validateOcloudDomain("API3.example.com", "tencentcloudenterprise_ocloud_alarm_route"); err == nil {
		t.Fatalf("expected uppercase API3 tenant domain to be rejected")
	}

	for _, allowed := range []string{"yunapi3.tce.example.com", "ops-api.custom.local", ""} {
		if err := validateOcloudDomain(allowed, "tencentcloudenterprise_ocloud_cam_user"); err != nil {
			t.Errorf("expected domain %q to be allowed, got: %v", allowed, err)
		}
	}
}

func TestOcloudAlarmExpandFlattenRoundTrip(t *testing.T) {
	rulesInput := []interface{}{
		map[string]interface{}{
			"name":       "high_cpu",
			"type":       "alert",
			"for":        "5m",
			"expr":       "cpu_usage > 80",
			"severity":   "warning",
			"desc":       "CPU high",
			"comment":    "test rule",
			"expr_act":   ">",
			"expr_val":   "80",
			"labels":     []interface{}{},
			"annotation": []interface{}{},
			"expr_array": []interface{}{
				map[string]interface{}{
					"name":       "cpu_usage",
					"op":         ">",
					"val":        "80",
					"scene_type": "metric",
				},
			},
		},
	}

	expanded := expandInfrastoreRules(rulesInput)
	if len(expanded) != 1 || *expanded[0].Name != "high_cpu" || *expanded[0].Expr != "cpu_usage > 80" {
		t.Fatalf("unexpected expanded rules: %+v", expanded)
	}
	flattened := flattenInfrastoreRules(expanded)
	if len(flattened) != 1 || flattened[0]["name"] != "high_cpu" || flattened[0]["severity"] != "warning" {
		t.Fatalf("unexpected flattened rules: %+v", flattened)
	}

	matchers := expandInfrastoreMatchers([]interface{}{
		map[string]interface{}{"type": 2, "name": "instance_id", "value": "ins-.*"},
	})
	fMatchers := flattenInfrastoreMatchers(matchers)
	if len(fMatchers) != 1 || fMatchers[0]["type"] != 2 || fMatchers[0]["value"] != "ins-.*" {
		t.Fatalf("unexpected flattened matchers: %+v", fMatchers)
	}

	sg := expandInfrastoreSilenceGroups([]interface{}{
		map[string]interface{}{
			"class": "metric",
			"group": []interface{}{map[string]interface{}{"name": "10", "value": "rg-a"}},
			"rules": []interface{}{map[string]interface{}{"name": "101", "value": "r-1"}},
		},
	})
	fsg := flattenInfrastoreSilenceGroups(sg)
	if len(fsg) != 1 || fsg[0]["class"] != "metric" {
		t.Fatalf("unexpected flattened silence groups: %+v", fsg)
	}

	strats := expandInfrastoreStrategies([]interface{}{
		map[string]interface{}{"id": 42, "name": "cpu-policy"},
	})
	fstrats := flattenInfrastoreStrategies(strats)
	if len(fstrats) != 1 || fstrats[0]["id"] != 42 || fstrats[0]["name"] != "cpu-policy" {
		t.Fatalf("unexpected flattened strategies: %+v", fstrats)
	}
}

func TestInfrastoreClientExtUnmarshal(t *testing.T) {
	rawGetRG := `{"Response":{"Status":200,"RequestId":"req-1","Data":{"Id":12,"Name":"rg-1","Product":"cvm","Interval":"1m","Enable":"true","Version":3}}}`
	var rgResp infrastore.GetRuleGroupDataResponse
	if err := json.Unmarshal([]byte(rawGetRG), &rgResp); err != nil {
		t.Fatalf("unmarshal GetRuleGroupDataResponse failed: %v", err)
	}
	if rgResp.Response == nil || rgResp.Response.Data == nil || *rgResp.Response.Data.Id != 12 || *rgResp.Response.Data.Version != 3 {
		t.Fatalf("unexpected GetRuleGroupDataResponse: %+v", rgResp)
	}

	rawSearchTpl := `{"Response":{"Status":200,"RequestId":"req-2","Data":{"TotalCount":1,"Groups":[{"Id":7,"Name":"tpl-1","Product":"cbs","Interval":"1m","Version":2}]}}}`
	var tplResp infrastore.SearchRuleGroupTemplesDataResponse
	if err := json.Unmarshal([]byte(rawSearchTpl), &tplResp); err != nil {
		t.Fatalf("unmarshal SearchRuleGroupTemplesDataResponse failed: %v", err)
	}
	if tplResp.Response == nil || tplResp.Response.Data == nil || *tplResp.Response.Data.TotalCount != 1 || len(tplResp.Response.Data.Groups) != 1 {
		t.Fatalf("unexpected SearchRuleGroupTemplesDataResponse: %+v", tplResp)
	}

	if err := checkInfrastoreStatus(helper.Int64(200), "TestAction"); err != nil {
		t.Errorf("expected status 200 to succeed, got %v", err)
	}
	if err := checkInfrastoreStatus(helper.Int64(204), "TestAction"); err != nil {
		t.Errorf("expected status 204 to succeed, got %v", err)
	}
	if err := checkInfrastoreStatus(helper.Int64(0), "TestAction"); err != nil {
		t.Errorf("expected status 0 to succeed, got %v", err)
	}
	if err := checkInfrastoreStatus(helper.Int64(500), "TestAction"); err == nil {
		t.Errorf("expected status 500 to fail")
	}
}

func TestOcloudCwhistleRouteContentTmplId(t *testing.T) {
	if _, ok := resourceTencentCloudOcloudCwhistleRoute().Schema["content_tmpl_id"]; !ok {
		t.Fatalf("expected content_tmpl_id in ocloud_cwhistle_route schema")
	}

	raw := `{"Id":10,"Name":"r-1","ContentTmplId":"ntpl-abc123","SendFiring":true,"SendResolved":false}`
	var route infrastore.CreateOrUpdateRoute
	if err := json.Unmarshal([]byte(raw), &route); err != nil {
		t.Fatalf("unmarshal CreateOrUpdateRoute failed: %v", err)
	}
	if route.ContentTmplId == nil || *route.ContentTmplId != "ntpl-abc123" {
		t.Fatalf("unexpected ContentTmplId: %+v", route.ContentTmplId)
	}
	encoded, err := json.Marshal(&route)
	if err != nil {
		t.Fatalf("marshal CreateOrUpdateRoute failed: %v", err)
	}
	var m map[string]interface{}
	if err := json.Unmarshal(encoded, &m); err != nil {
		t.Fatalf("unmarshal encoded route failed: %v", err)
	}
	if m["ContentTmplId"] != "ntpl-abc123" {
		t.Fatalf("expected serialized ContentTmplId=ntpl-abc123, got %v", m["ContentTmplId"])
	}
}

func TestOcloudCvmAndCbsHelpers(t *testing.T) {
	if got := normalizeOcloudCvmCpu(400); got != 4 {
		t.Errorf("expected 400 centi-cores -> 4 cores, got %d", got)
	}
	if got := normalizeOcloudCvmCpu(3200); got != 32 {
		t.Errorf("expected 3200 centi-cores -> 32 cores, got %d", got)
	}
	if got := normalizeOcloudCvmCpu(4); got != 4 {
		t.Errorf("expected 4 cores -> 4 cores, got %d", got)
	}

	if !isOcloudDiskDeleted(nil) {
		t.Errorf("expected nil disk to be treated as deleted")
	}
	if !isOcloudDiskDeleted(&ocloudcbs.Disk{LifeState: helper.String("DELETED")}) {
		t.Errorf("expected LifeState=DELETED disk to be treated as deleted")
	}
	if !isOcloudDiskDeleted(&ocloudcbs.Disk{DiskState: helper.String("TO_RECYCLE")}) {
		t.Errorf("expected DiskState=TO_RECYCLE disk to be treated as deleted")
	}
	if isOcloudDiskDeleted(&ocloudcbs.Disk{LifeState: helper.String("NORMAL"), DiskState: helper.String("UNATTACHED")}) {
		t.Errorf("expected NORMAL/UNATTACHED disk to not be treated as deleted")
	}

	if !isOcloudSnapshotDeleted(&ocloudcbs.Snapshot{SnapshotState: helper.String("DELETING")}) {
		t.Errorf("expected SnapshotState=DELETING to be treated as deleted")
	}
	if isOcloudSnapshotDeleted(&ocloudcbs.Snapshot{SnapshotState: helper.String("NORMAL")}) {
		t.Errorf("expected SnapshotState=NORMAL to not be treated as deleted")
	}

	if err := validateOcloudDomain("api3.tce.example.com", "tencentcloudenterprise_ocloud_cbs_storage"); err == nil {
		t.Errorf("expected api3 domain to be rejected for ocloud_cbs_storage")
	}
	if err := validateOcloudDomain("api3.tce.example.com", "tencentcloudenterprise_ocloud_cvm_instance"); err == nil {
		t.Errorf("expected api3 domain to be rejected for ocloud_cvm_instance")
	}
}

func TestOcloudDualPlaneRouting(t *testing.T) {
	tenantConn := &connectivity.TencentCloudClient{Domain: "api3.tce.example.com"}
	ocloudConn := &connectivity.TencentCloudClient{Domain: "yunapi3.tce.example.com"}

	// Hybrid: both configured -> tenant goes to api3, ocloud routes transparently to yunapi3
	hybrid := &TencentCloudClient{apiV3Conn: tenantConn, ocloudConn: ocloudConn}
	if err := validateTenantEndpoint(hybrid, "tencentcloudenterprise_cvm_instance"); err != nil {
		t.Errorf("expected tenant resource allowed on hybrid provider, got: %v", err)
	}
	scoped, err := ocloudMeta(hybrid, "tencentcloudenterprise_ocloud_cwhistle_route")
	if err != nil {
		t.Fatalf("expected ocloudMeta to succeed on hybrid provider, got: %v", err)
	}
	if scoped.apiV3Conn != ocloudConn {
		t.Fatalf("expected scoped apiV3Conn to point to ocloudConn")
	}

	// Single-plane TCE-Lite: only top-level yunapi3 configured
	lite := &TencentCloudClient{apiV3Conn: ocloudConn}
	if err := validateTenantEndpoint(lite, "tencentcloudenterprise_cvm_instance"); err == nil {
		t.Errorf("expected tenant resource to be rejected on yunapi3")
	}
	scopedLite, err := ocloudMeta(lite, "tencentcloudenterprise_ocloud_cvm_instance")
	if err != nil || scopedLite.apiV3Conn != ocloudConn {
		t.Fatalf("expected ocloudMeta fallback to apiV3Conn on pure TCE-Lite, got err=%v", err)
	}

	// Ocloud-only block (no top-level tenant creds)
	oOnly := &TencentCloudClient{ocloudConn: ocloudConn}
	if err := validateTenantEndpoint(oOnly, "tencentcloudenterprise_cvm_instance"); err == nil {
		t.Errorf("expected tenant resource to be rejected when only ocloud {} is set")
	}
	if _, err := ocloudMeta(oOnly, "tencentcloudenterprise_ocloud_cbs_storage"); err != nil {
		t.Fatalf("expected ocloudMeta to succeed when only ocloud {} is set, got: %v", err)
	}

	// Tenant-only: ocloud rejected with hint
	tOnly := &TencentCloudClient{apiV3Conn: tenantConn}
	if _, err := ocloudMeta(tOnly, "tencentcloudenterprise_ocloud_cam_user"); err == nil {
		t.Errorf("expected ocloudMeta to reject api3 tenant-only provider")
	}
}
