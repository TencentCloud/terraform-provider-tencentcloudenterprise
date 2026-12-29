/*
Use this data source to query OSP CWhistle (infrastore) notice content templates (`DescribeNoticeContentTmpls`).

# Example Usage

```hcl
data "tencentcloudenterprise_ocloud_cwhistle_notice_content_templates" "example" {
  name = "default_notification_template"
}
```
*/
package tencentcloud

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	infrastore "terraform-provider-tencentcloudenterprise/sdk/infrastore/v20200630"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
)

func init() {
	registerDataDescriptionProvider("tencentcloudenterprise_ocloud_cwhistle_notice_content_templates", CNDescription{
		TerraformTypeCN: "云哨通知内容模板列表",
		DescriptionCN:   "查询 OSP 云哨（infrastore）新版通知内容模板列表（仅限运营端 `yunapi3`）。",
		AttributesCN: map[string]string{
			"template_id":      "模板唯一 ID（如 ntpl-xxxxxx）",
			"name":             "模板名称",
			"template_sources": "模板来源过滤（1 预置，2 自定义）",
			"total_count":      "匹配总数",
			"templates":        "模板列表",
		},
	})
}

func dataSourceTencentCloudOcloudCwhistleNoticeContentTemplates() *schema.Resource {
	return wrapOcloudDataSource(&schema.Resource{
		Read:        dataSourceTencentCloudOcloudCwhistleNoticeContentTemplatesRead,
		Description: "Use this data source to query OSP CWhistle (infrastore) notice content templates.",
		Schema: map[string]*schema.Schema{
			"template_id":      {Type: schema.TypeString, Optional: true, Description: "Filter by template ID."},
			"name":             {Type: schema.TypeString, Optional: true, Description: "Filter by template name."},
			"template_sources": {Type: schema.TypeList, Optional: true, Elem: &schema.Schema{Type: schema.TypeInt}, Description: "Filter by template source (1 preset, 2 custom)."},
			"total_count":      {Type: schema.TypeInt, Computed: true, Description: "Total number of matching templates."},
			"templates": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "List of matching notice content templates.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"template_id":     {Type: schema.TypeString, Computed: true, Description: "Template ID."},
						"name":            {Type: schema.TypeString, Computed: true, Description: "Template name."},
						"matching_source": {Type: schema.TypeString, Computed: true, Description: "Alarm source."},
						"template_source": {Type: schema.TypeInt, Computed: true, Description: "Template source."},
						"created_at":      {Type: schema.TypeString, Computed: true, Description: "Creation timestamp."},
						"updated_at":      {Type: schema.TypeString, Computed: true, Description: "Last update timestamp."},
						"updated_by":      {Type: schema.TypeString, Computed: true, Description: "Updater username."},
					},
				},
			},
		},
	}, "tencentcloudenterprise_ocloud_cwhistle_notice_content_templates", "Use this data source to query OSP CWhistle (infrastore) notice content templates (operations gateway `yunapi3` only).")
}

func dataSourceTencentCloudOcloudCwhistleNoticeContentTemplatesRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("data_source.tencentcloudenterprise_ocloud_cwhistle_notice_content_templates.read")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	cmd := &infrastore.DescribeNoticeContentTmplsCommand{
		Offset: helper.Int64(0),
		Limit:  helper.Int64(100),
	}
	if v, ok := d.GetOk("template_id"); ok {
		cmd.Id = helper.String(v.(string))
	}
	if v, ok := d.GetOk("name"); ok {
		cmd.Name = helper.String(v.(string))
	}
	if v, ok := d.GetOk("template_sources"); ok {
		raw := v.([]interface{})
		sources := make([]*int64, 0, len(raw))
		for _, item := range raw {
			sources = append(sources, helper.Int64(int64(item.(int))))
		}
		cmd.TemplateSources = sources
	}

	items, total, err := service.DescribeNoticeContentTmplsByFilter(ctx, cmd)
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
			m["template_id"] = *it.Id
			ids = append(ids, *it.Id)
		}
		if it.Name != nil {
			m["name"] = *it.Name
		}
		if it.MatchingSource != nil {
			m["matching_source"] = *it.MatchingSource
		}
		if it.TemplateSource != nil {
			m["template_source"] = int(*it.TemplateSource)
		}
		if it.CreatedAt != nil {
			m["created_at"] = *it.CreatedAt
		}
		if it.UpdatedAt != nil {
			m["updated_at"] = *it.UpdatedAt
		}
		if it.UpdatedBy != nil {
			m["updated_by"] = *it.UpdatedBy
		}
		list = append(list, m)
	}

	d.SetId(helper.DataResourceIdsHash(ids))
	_ = d.Set("total_count", int(total))
	return d.Set("templates", list)
}
