/*
Use this data source to query detailed information of CAM policies

# Example Usage

```hcl
# query by policy_id

	data "tencentcloudenterprise_cam_policies" "foo" {
	  policy_id = tencentcloudenterprise_cam_policy.foo.id
	}

# query by policy_id and name

	data "tencentcloudenterprise_cam_policies" "bar" {
	  policy_id = tencentcloudenterprise_cam_policy.foo.id
	  name      = "tf-auto-test"
	}

```
*/
package tencentcloud

import (
	"context"
	"log"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	cam "terraform-provider-tencentcloudenterprise/sdk/cam/v20190116"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
)

func init() {
	registerDataDescriptionProvider("tencentcloudenterprise_cam_policies", CNDescription{
		TerraformTypeCN: "CAM策略列表",
		DescriptionCN:   "用于查询 CAM 策略信息的列表。",
		AttributesCN: map[string]string{
			"name":         "策略名称",
			"policy_id":    "策略 ID",
			"description":  "策略描述",
			"type":         "策略类型 (1: 自定义策略; 2: 预设策略)",
			"create_mode":  "创建模式 (1: 按产品或项目权限创建; 2: 按策略语法创建)",
			"policy_list":  "策略列表",
			"attachments":  "关联实体数量",
			"service_type": "关联产品名称",
			"create_time":  "创建时间",
		},
	})
}

func dataSourceTencentCloudCamPolicies() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceTencentCloudCamPoliciesRead,

		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Name of the CAM policy to be queried.",
			},
			"policy_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "ID of CAM policy to be queried.",
			},
			"description": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The description of the CAM policy.",
			},
			"type": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validateAllowedIntValue([]int{1, 2}),
				Description:  "Type of the policy strategy. Valid values: `1`, `2`. `1` means customer strategy and `2` means preset strategy.",
			},
			"create_mode": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validateAllowedIntValue([]int{1, 2}),
				Description:  "Mode of creation of policy strategy. Valid values: `1`, `2`. `1` means policy was created with console, and `2` means it was created by strategies.",
			},
			"result_output_file": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Used to save results.",
			},
			"policy_list": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "A list of CAM policies. Each element contains the following attributes:",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Name of CAM policy.",
						},
						"description": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Description of CAM policy.",
						},
						"attachments": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Number of attached users.",
						},
						"service_type": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Name of attached products.",
						},
						"create_time": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Create time of the CAM policy.",
						},
						"type": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Type of the policy strategy. `1` means customer strategy and `2` means preset strategy.",
						},
						"create_mode": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Mode of creation of policy strategy. `1` means policy was created with console, and `2` means it was created by strategies.",
						},
						"policy_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "ID of the policy strategy.",
						},
					},
				},
			},
		},
	}
}

func dataSourceTencentCloudCamPoliciesRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("data_source.tencentcloudenterprise_cam_policies.read")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)

	params := make(map[string]interface{})
	if v, ok := d.GetOk("policy_id"); ok {
		policyId, e := strconv.Atoi(v.(string))
		if e != nil {
			return e
		} else {
			params["policy_id"] = policyId
		}
	}
	if v, ok := d.GetOk("name"); ok {
		params["name"] = v.(string)
	}
	if v, ok := d.GetOk("description"); ok {
		params["description"] = v.(string)
	}
	if v, ok := d.GetOk("create_mode"); ok {
		params["create_mode"] = v.(int)
	}
	if v, ok := d.GetOk("type"); ok {
		params["type"] = v.(int)
	}

	camService := CamService{
		client: meta.(*TencentCloudClient).apiV3Conn,
	}
	var policies []*cam.StrategyInfo
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		results, e := camService.DescribePoliciesByFilter(ctx, params)
		if e != nil {
			return retryError(e, InternalError)
		}
		policies = results
		return nil
	})
	if err != nil {
		log.Printf("[CRITAL]%s read CAM policies failed, reason:%s\n", logId, err.Error())
		return err
	}
	policyList := make([]map[string]interface{}, 0, len(policies))
	ids := make([]string, 0, len(policies))
	for _, policy := range policies {
		if policy == nil || policy.PolicyId == nil || policy.PolicyName == nil {
			continue
		}
		mapping := map[string]interface{}{
			"name":      *policy.PolicyName,
			"policy_id": strconv.Itoa(int(*policy.PolicyId)),
		}
		if policy.Attachments != nil {
			mapping["attachments"] = int(*policy.Attachments)
		}
		if policy.AddTime != nil {
			mapping["create_time"] = *policy.AddTime
		}
		if policy.ServiceType != nil {
			mapping["service_type"] = *policy.ServiceType
		}
		if policy.CreateMode != nil {
			mapping["create_mode"] = int(*policy.CreateMode)
		}
		if policy.Type != nil {
			mapping["type"] = int(*policy.Type)
		}
		if policy.Description != nil {
			mapping["description"] = *policy.Description
		}
		policyList = append(policyList, mapping)
		ids = append(ids, strconv.Itoa(int(*policy.PolicyId)))
	}

	d.SetId(helper.DataResourceIdsHash(ids))
	if e := d.Set("policy_list", policyList); e != nil {
		log.Printf("[CRITAL]%s provider set policy list fail, reason:%s\n", logId, e.Error())
		return e
	}

	output, ok := d.GetOk("result_output_file")
	if ok && output.(string) != "" {
		if e := writeToFile(output.(string), policyList); e != nil {
			return e
		}
	}

	return nil
}
