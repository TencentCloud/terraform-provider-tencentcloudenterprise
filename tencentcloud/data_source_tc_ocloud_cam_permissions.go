package tencentcloud

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

func init() {
	registerDataDescriptionProvider("tencentcloudenterprise_ocloud_cam_users", CNDescription{
		TerraformTypeCN: "运营端（Ocloud）子用户列表",
		DescriptionCN:   "查询 运营端（Ocloud）子用户列表（仅限运营端 `yunapi3`）。",
		AttributesCN: map[string]string{
			"name":               "用户名",
			"remark":             "备注",
			"phone_num":          "手机号码",
			"country_code":       "国家代码",
			"email":              "邮箱",
			"uin":                "帐号 UIN",
			"uid":                "子用户 UID",
			"console_login":      "是否允许登录控制台",
			"result_output_file": "用于保存结果的文件路径",
			"user_list":          "用户列表",
		},
	})
	registerDataDescriptionProvider("tencentcloudenterprise_ocloud_cam_groups", CNDescription{
		TerraformTypeCN: "运营端（Ocloud）用户组列表",
		DescriptionCN:   "查询 运营端（Ocloud）用户组列表（仅限运营端 `yunapi3`）。",
		AttributesCN: map[string]string{
			"name":               "用户组名称",
			"group_id":           "用户组 ID",
			"remark":             "备注",
			"result_output_file": "用于保存结果的文件路径",
			"group_list":         "用户组列表",
		},
	})
	registerDataDescriptionProvider("tencentcloudenterprise_ocloud_cam_policies", CNDescription{
		TerraformTypeCN: "运营端（Ocloud）策略列表",
		DescriptionCN:   "查询 运营端（Ocloud）预设及自定义策略列表（仅限运营端 `yunapi3`）。",
		AttributesCN: map[string]string{
			"name":               "策略名称",
			"policy_id":          "策略 ID",
			"description":        "策略描述",
			"type":               "策略类型 (1: 自定义策略; 2: 预设策略)",
			"create_mode":        "创建模式 (1: 按产品或项目权限创建; 2: 按策略语法创建)",
			"result_output_file": "用于保存结果的文件路径",
			"policy_list":        "策略列表",
		},
	})
}

func wrapOcloudDataSource(base *schema.Resource, dataSourceType, description string) *schema.Resource {
	ds := *base
	ds.Description = description
	origRead := base.Read
	ds.Read = func(d *schema.ResourceData, meta interface{}) error {
		if err := validateOcloudEndpoint(meta, dataSourceType); err != nil {
			return err
		}
		return wrapOcloudApiError(meta, dataSourceType, origRead(d, meta))
	}
	return &ds
}

// dataSourceTencentCloudOcloudCamUsers queries Ocloud operations-console sub-users.
func dataSourceTencentCloudOcloudCamUsers() *schema.Resource {
	return wrapOcloudDataSource(
		dataSourceTencentCloudCamUsers(),
		"tencentcloudenterprise_ocloud_cam_users",
		"Use this data source to query Ocloud operations-console sub-users (operations gateway `yunapi3` only).",
	)
}

// dataSourceTencentCloudOcloudCamGroups queries Ocloud operations-console user groups.
func dataSourceTencentCloudOcloudCamGroups() *schema.Resource {
	return wrapOcloudDataSource(
		dataSourceTencentCloudCamGroups(),
		"tencentcloudenterprise_ocloud_cam_groups",
		"Use this data source to query Ocloud operations-console user groups (operations gateway `yunapi3` only).",
	)
}

// dataSourceTencentCloudOcloudCamPolicies queries Ocloud operations-console preset and custom policies.
func dataSourceTencentCloudOcloudCamPolicies() *schema.Resource {
	return wrapOcloudDataSource(
		dataSourceTencentCloudCamPolicies(),
		"tencentcloudenterprise_ocloud_cam_policies",
		"Use this data source to query Ocloud operations-console preset and custom policies (operations gateway `yunapi3` only).",
	)
}
