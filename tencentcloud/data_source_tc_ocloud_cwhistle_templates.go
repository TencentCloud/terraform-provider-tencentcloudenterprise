/*
Use this data source to query OSP CWhistle (infrastore) templates (`ListInfraTemplates`).

# Example Usage

```hcl
data "tencentcloudenterprise_ocloud_cwhistle_templates" "example" {
  product = "cvm"
}
```
*/
package tencentcloud

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	infrastore "terraform-provider-tencentcloudenterprise/sdk/infrastore/v20200630"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
)

func init() {
	registerDataDescriptionProvider("tencentcloudenterprise_ocloud_cwhistle_templates", CNDescription{
		TerraformTypeCN: "云哨模板列表",
		DescriptionCN:   "查询 OSP 云哨（infrastore）新版告警策略模板列表（仅限运营端 `yunapi3`）。",
		AttributesCN: map[string]string{
			"ids":           "按模板 ID（逗号分隔）过滤",
			"name":          "模板名称",
			"product":       "所属产品",
			"module":        "所属模块",
			"biz_type":      "业务类型（metric/log/event）",
			"template_type": "模板类型",
			"source_type":   "模板来源",
			"total_count":   "匹配总数",
			"templates":     "模板列表",
		},
	})
}

func dataSourceTencentCloudOcloudCwhistleTemplates() *schema.Resource {
	return wrapOcloudDataSource(&schema.Resource{
		Read:        dataSourceTencentCloudOcloudCwhistleTemplatesRead,
		Description: "Use this data source to query OSP CWhistle (infrastore) templates.",
		Schema: map[string]*schema.Schema{
			"ids":           {Type: schema.TypeString, Optional: true, Description: "Comma-separated template IDs."},
			"name":          {Type: schema.TypeString, Optional: true, Description: "Filter by name."},
			"product":       {Type: schema.TypeString, Optional: true, Description: "Filter by product."},
			"module":        {Type: schema.TypeString, Optional: true, Description: "Filter by module."},
			"biz_type":      {Type: schema.TypeString, Optional: true, Description: "Filter by business type."},
			"template_type": {Type: schema.TypeString, Optional: true, Description: "Filter by template type."},
			"source_type":   {Type: schema.TypeString, Optional: true, Description: "Filter by source type."},
			"total_count":   {Type: schema.TypeInt, Computed: true, Description: "Total number of matching templates."},
			"templates": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "List of matching templates.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"template_id":   {Type: schema.TypeInt, Computed: true, Description: "Template ID."},
						"name":          {Type: schema.TypeString, Computed: true, Description: "Template name."},
						"product":       {Type: schema.TypeString, Computed: true, Description: "Product name."},
						"module":        {Type: schema.TypeString, Computed: true, Description: "Module name."},
						"biz_type":      {Type: schema.TypeString, Computed: true, Description: "Business type."},
						"template_type": {Type: schema.TypeString, Computed: true, Description: "Template type."},
						"source_type":   {Type: schema.TypeString, Computed: true, Description: "Source type."},
						"content":       {Type: schema.TypeString, Computed: true, Description: "Template content JSON."},
						"version":       {Type: schema.TypeInt, Computed: true, Description: "Version."},
						"created":       {Type: schema.TypeString, Computed: true, Description: "Creation timestamp."},
						"updated":       {Type: schema.TypeString, Computed: true, Description: "Last update timestamp."},
					},
				},
			},
		},
	}, "tencentcloudenterprise_ocloud_cwhistle_templates", "Use this data source to query OSP CWhistle (infrastore) templates (operations gateway `yunapi3` only).")
}

func dataSourceTencentCloudOcloudCwhistleTemplatesRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("data_source.tencentcloudenterprise_ocloud_cwhistle_templates.read")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	params := &infrastore.ListInfraTemplates{
		Offset: helper.Int64(0),
		Limit:  helper.Int64(100),
	}
	if v, ok := d.GetOk("ids"); ok {
		params.Ids = helper.String(v.(string))
	}
	if v, ok := d.GetOk("name"); ok {
		params.Name = helper.String(v.(string))
	}
	if v, ok := d.GetOk("product"); ok {
		params.Product = helper.String(v.(string))
	}
	if v, ok := d.GetOk("module"); ok {
		params.Module = helper.String(v.(string))
	}
	if v, ok := d.GetOk("biz_type"); ok {
		params.BizType = helper.String(v.(string))
	}
	if v, ok := d.GetOk("template_type"); ok {
		params.TemplateType = helper.String(v.(string))
	}
	if v, ok := d.GetOk("source_type"); ok {
		params.SourceType = helper.String(v.(string))
	}

	items, total, err := service.DescribeInfraTemplatesByFilter(ctx, params)
	if err != nil {
		return err
	}

	ids := make([]string, 0, len(items))
	list := make([]map[string]interface{}, 0, len(items))
	for _, it := range items {
		if it == nil {
			continue
		}
		m := map[string]interface{}{}
		if it.Id != nil {
			m["template_id"] = int(*it.Id)
			ids = append(ids, fmt.Sprintf("%d", *it.Id))
		}
		if it.Name != nil {
			m["name"] = *it.Name
		}
		if it.Product != nil {
			m["product"] = *it.Product
		}
		if it.Module != nil {
			m["module"] = *it.Module
		}
		if it.BizType != nil {
			m["biz_type"] = *it.BizType
		}
		if it.TemplateType != nil {
			m["template_type"] = *it.TemplateType
		}
		if it.SourceType != nil {
			m["source_type"] = *it.SourceType
		}
		if it.Content != nil {
			m["content"] = *it.Content
		}
		if it.Version != nil {
			m["version"] = int(*it.Version)
		}
		if it.Created != nil {
			m["created"] = *it.Created
		}
		if it.Updated != nil {
			m["updated"] = *it.Updated
		}
		list = append(list, m)
	}

	d.SetId(helper.DataResourceIdsHash(ids))
	_ = d.Set("total_count", int(total))
	return d.Set("templates", list)
}
