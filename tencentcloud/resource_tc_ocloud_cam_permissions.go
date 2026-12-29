package tencentcloud

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

func init() {
	registerResourceDescriptionProvider("tencentcloudenterprise_ocloud_cam_group", CNDescription{
		TerraformTypeCN: "运营端（Ocloud）用户组",
		DescriptionCN:   "提供 运营端（Ocloud）用户组资源（仅限运营端 `yunapi3`），用于创建和管理运营端用户组。",
		AttributesCN: map[string]string{
			"name":        "用户组名称",
			"remark":      "备注",
			"channel":     "消息接收渠道",
			"create_time": "创建时间",
			"group_type":  "用户组类型",
		},
	})
	registerResourceDescriptionProvider("tencentcloudenterprise_ocloud_cam_group_membership", CNDescription{
		TerraformTypeCN: "运营端（Ocloud）用户组成员",
		DescriptionCN:   "提供 运营端（Ocloud）用户组与子用户关联资源（仅限运营端 `yunapi3`）。",
		AttributesCN: map[string]string{
			"group_id":   "用户组 ID",
			"user_names": "用户组下的子用户名称集合",
		},
	})
	registerResourceDescriptionProvider("tencentcloudenterprise_ocloud_cam_policy", CNDescription{
		TerraformTypeCN: "运营端（Ocloud）策略",
		DescriptionCN:   "提供 运营端（Ocloud）自定义权限策略资源（仅限运营端 `yunapi3`），支持 JSON 2.0 策略语法。",
		AttributesCN: map[string]string{
			"name":        "策略名称",
			"document":    "策略文档",
			"description": "策略描述",
			"type":        "策略类型",
			"create_time": "创建时间",
			"update_time": "更新时间",
		},
	})
	registerResourceDescriptionProvider("tencentcloudenterprise_ocloud_cam_user_policy_attachment", CNDescription{
		TerraformTypeCN: "运营端（Ocloud）用户策略关联",
		DescriptionCN:   "提供 运营端（Ocloud）用户关联策略资源（仅限运营端 `yunapi3`）。",
		AttributesCN: map[string]string{
			"user_id":     "关联的运营端子用户 ID",
			"policy_id":   "策略 ID",
			"create_mode": "创建模式",
			"policy_type": "策略类型",
			"create_time": "创建时间",
			"policy_name": "策略名称",
		},
	})
	registerResourceDescriptionProvider("tencentcloudenterprise_ocloud_cam_group_policy_attachment", CNDescription{
		TerraformTypeCN: "运营端（Ocloud）用户组策略关联",
		DescriptionCN:   "提供 运营端（Ocloud）用户组关联策略资源（仅限运营端 `yunapi3`）。",
		AttributesCN: map[string]string{
			"group_id":    "关联的运营端用户组 ID",
			"policy_id":   "策略 ID",
			"create_mode": "创建模式",
			"policy_type": "策略类型",
			"create_time": "创建时间",
			"policy_name": "策略名称",
		},
	})
}

func wrapOcloudResource(base *schema.Resource, resourceType, description string) *schema.Resource {
	r := *base
	r.Description = description

	if base.Create != nil {
		origCreate := base.Create
		r.Create = func(d *schema.ResourceData, meta interface{}) error {
			if err := validateOcloudEndpoint(meta, resourceType); err != nil {
				return err
			}
			return wrapOcloudApiError(meta, resourceType, origCreate(d, meta))
		}
	}
	if base.Read != nil {
		origRead := base.Read
		r.Read = func(d *schema.ResourceData, meta interface{}) error {
			if err := validateOcloudEndpoint(meta, resourceType); err != nil {
				return err
			}
			return wrapOcloudApiError(meta, resourceType, origRead(d, meta))
		}
	}
	if base.Update != nil {
		origUpdate := base.Update
		r.Update = func(d *schema.ResourceData, meta interface{}) error {
			if err := validateOcloudEndpoint(meta, resourceType); err != nil {
				return err
			}
			return wrapOcloudApiError(meta, resourceType, origUpdate(d, meta))
		}
	}
	if base.Delete != nil {
		origDelete := base.Delete
		r.Delete = func(d *schema.ResourceData, meta interface{}) error {
			if err := validateOcloudEndpoint(meta, resourceType); err != nil {
				return err
			}
			return wrapOcloudApiError(meta, resourceType, origDelete(d, meta))
		}
	}
	return &r
}

// resourceTencentCloudOcloudCamGroup provides Ocloud operations-console user group management.
func resourceTencentCloudOcloudCamGroup() *schema.Resource {
	return wrapOcloudResource(
		resourceTencentCloudCamGroup(),
		"tencentcloudenterprise_ocloud_cam_group",
		"Provides a resource to manage a Ocloud operations-console user group (operations gateway `yunapi3` only).",
	)
}

// resourceTencentCloudOcloudCamGroupMembership provides Ocloud operations-console user group membership management.
func resourceTencentCloudOcloudCamGroupMembership() *schema.Resource {
	return wrapOcloudResource(
		resourceTencentCloudCamGroupMembership(),
		"tencentcloudenterprise_ocloud_cam_group_membership",
		"Provides a resource to manage Ocloud operations-console user group memberships (operations gateway `yunapi3` only).",
	)
}

// resourceTencentCloudOcloudCamPolicy provides Ocloud operations-console custom policy management.
func resourceTencentCloudOcloudCamPolicy() *schema.Resource {
	return wrapOcloudResource(
		resourceTencentCloudCamPolicy(),
		"tencentcloudenterprise_ocloud_cam_policy",
		"Provides a resource to manage a Ocloud operations-console custom policy (operations gateway `yunapi3` only).",
	)
}

// resourceTencentCloudOcloudCamUserPolicyAttachment provides Ocloud operations-console user-policy attachment management.
func resourceTencentCloudOcloudCamUserPolicyAttachment() *schema.Resource {
	return wrapOcloudResource(
		resourceTencentCloudCamUserPolicyAttachment(),
		"tencentcloudenterprise_ocloud_cam_user_policy_attachment",
		"Provides a resource to attach a policy to a Ocloud operations-console sub-user (operations gateway `yunapi3` only).",
	)
}

// resourceTencentCloudOcloudCamGroupPolicyAttachment provides Ocloud operations-console group-policy attachment management.
func resourceTencentCloudOcloudCamGroupPolicyAttachment() *schema.Resource {
	return wrapOcloudResource(
		resourceTencentCloudCamGroupPolicyAttachment(),
		"tencentcloudenterprise_ocloud_cam_group_policy_attachment",
		"Provides a resource to attach a policy to a Ocloud operations-console user group (operations gateway `yunapi3` only).",
	)
}
