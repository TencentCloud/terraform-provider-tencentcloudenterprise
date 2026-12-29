/*
Provides a resource to create and manage an OSP CWhistle (infrastore) notification content template (`NoticeContentTmpl`).

# Example Usage

```hcl
resource "tencentcloudenterprise_ocloud_cwhistle_notice_content_template" "example" {
  name            = "tf-example-notice-tmpl"
  matching_source = "MT_PROME"

  notice_contents {
    matching_channel = "email"

    content_templates {
      matching_status = "firing"
      title           = base64encode("[Alarm] {{ .AlertObject }}")
      content         = base64encode("Firing: {{ .AlertObject }}")
    }
  }
}
```

# Import

Infrastore notice content template can be imported using its string id (e.g. `ntpl-xxxxxxxx`), e.g.

```
$ terraform import tencentcloudenterprise_ocloud_cwhistle_notice_content_template.example ntpl-xxxxxxxx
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
	registerResourceDescriptionProvider("tencentcloudenterprise_ocloud_cwhistle_notice_content_template", CNDescription{
		TerraformTypeCN: "云哨通知内容模板",
		DescriptionCN:   "提供 OSP 云哨（infrastore）新版通知内容模板资源（CreateNoticeContentTmpl/DescribeNoticeContentTmpl/ModifyNoticeContentTmpl/DeleteNoticeContentTmpls）（仅限运营端 `yunapi3`）。",
		AttributesCN: map[string]string{
			"name":            "模板名称",
			"matching_source": "告警源标识（如 MT_PROME）",
			"template_source": "模板来源（1 预置，2 自定义）",
			"notice_contents": "按渠道划分的通知内容模板列表",
			"created_at":      "创建时间",
			"updated_at":      "更新时间",
			"updated_by":      "更新人",
		},
	})
}

func resourceTencentCloudOcloudCwhistleNoticeContentTemplate() *schema.Resource {
	return wrapOcloudResource(&schema.Resource{
		Create: resourceTencentCloudOcloudCwhistleNoticeContentTemplateCreate,
		Read:   resourceTencentCloudOcloudCwhistleNoticeContentTemplateRead,
		Update: resourceTencentCloudOcloudCwhistleNoticeContentTemplateUpdate,
		Delete: resourceTencentCloudOcloudCwhistleNoticeContentTemplateDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Description: "Provides a resource to create and manage an OSP CWhistle (infrastore) notice content template.",
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Notification content template name.",
			},
			"matching_source": {
				Type:        schema.TypeString,
				Optional:    true,
				Default:     "MT_PROME",
				Description: "Alarm source identifier (e.g. `MT_PROME`).",
			},
			"template_source": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "Template source: `1` (system preset) or `2` (custom).",
			},
			"notice_contents": {
				Type:        schema.TypeList,
				Required:    true,
				MinItems:    1,
				Description: "Per-channel notification content templates.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"matching_channel": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Channel name (`email`, `sms`, `wecom`, `voice`, `callback`).",
						},
						"content_templates": {
							Type:        schema.TypeList,
							Required:    true,
							MinItems:    1,
							Description: "Templates by alarm status.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"matching_status": {
										Type:        schema.TypeString,
										Required:    true,
										Description: "Alarm status (`firing` or `resolved`).",
									},
									"title": {
										Type:        schema.TypeString,
										Optional:    true,
										Description: "Base64-encoded notification title template.",
									},
									"content": {
										Type:        schema.TypeString,
										Optional:    true,
										Description: "Base64-encoded notification body template.",
									},
									"req_body": {
										Type:        schema.TypeString,
										Optional:    true,
										Description: "Base64-encoded HTTP request body template for callback channel.",
									},
									"req_headers": {
										Type:        schema.TypeList,
										Optional:    true,
										Description: "HTTP headers for callback channel.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"name":  {Type: schema.TypeString, Required: true, Description: "Header key."},
												"value": {Type: schema.TypeString, Required: true, Description: "Header value."},
											},
										},
									},
								},
							},
						},
					},
				},
			},
			"created_at": {Type: schema.TypeString, Computed: true, Description: "Creation timestamp."},
			"updated_at": {Type: schema.TypeString, Computed: true, Description: "Last update timestamp."},
			"updated_by": {Type: schema.TypeString, Computed: true, Description: "Last updater username."},
		},
	}, "tencentcloudenterprise_ocloud_cwhistle_notice_content_template", "Provides a resource to create and manage an OSP CWhistle (infrastore) notice content template (operations gateway `yunapi3` only).")
}

func expandInfrastoreNoticeContents(raw []interface{}) []*infrastore.NoticeContentEntry {
	res := make([]*infrastore.NoticeContentEntry, 0, len(raw))
	for _, entry := range raw {
		em := entry.(map[string]interface{})
		ce := &infrastore.NoticeContentEntry{
			MatchingChannel: helper.String(em["matching_channel"].(string)),
		}
		if tList, ok := em["content_templates"].([]interface{}); ok {
			items := make([]*infrastore.NoticeContentItem, 0, len(tList))
			for _, ti := range tList {
				tm := ti.(map[string]interface{})
				it := &infrastore.NoticeContentItem{
					MatchingStatus: helper.String(tm["matching_status"].(string)),
				}
				if v, ok := tm["title"].(string); ok && v != "" {
					it.Title = helper.String(v)
				}
				if v, ok := tm["content"].(string); ok && v != "" {
					it.Content = helper.String(v)
				}
				if v, ok := tm["req_body"].(string); ok && v != "" {
					it.ReqBody = helper.String(v)
				}
				if hList, ok := tm["req_headers"].([]interface{}); ok && len(hList) > 0 {
					headers := make([]*infrastore.NoticeContentHeader, 0, len(hList))
					for _, hi := range hList {
						hm := hi.(map[string]interface{})
						headers = append(headers, &infrastore.NoticeContentHeader{
							Name:  helper.String(hm["name"].(string)),
							Value: helper.String(hm["value"].(string)),
						})
					}
					it.ReqHeaders = headers
				}
				items = append(items, it)
			}
			ce.ContentTemplates = items
		}
		res = append(res, ce)
	}
	return res
}

func flattenInfrastoreNoticeContents(entries []*infrastore.NoticeContentEntry) []map[string]interface{} {
	if len(entries) == 0 {
		return nil
	}
	res := make([]map[string]interface{}, 0, len(entries))
	for _, e := range entries {
		if e == nil {
			continue
		}
		em := map[string]interface{}{}
		if e.MatchingChannel != nil {
			em["matching_channel"] = *e.MatchingChannel
		}
		if len(e.ContentTemplates) > 0 {
			items := make([]map[string]interface{}, 0, len(e.ContentTemplates))
			for _, it := range e.ContentTemplates {
				if it == nil {
					continue
				}
				im := map[string]interface{}{}
				if it.MatchingStatus != nil {
					im["matching_status"] = *it.MatchingStatus
				}
				if it.Title != nil {
					im["title"] = *it.Title
				}
				if it.Content != nil {
					im["content"] = *it.Content
				}
				if it.ReqBody != nil {
					im["req_body"] = *it.ReqBody
				}
				if len(it.ReqHeaders) > 0 {
					headers := make([]map[string]interface{}, 0, len(it.ReqHeaders))
					for _, h := range it.ReqHeaders {
						if h == nil {
							continue
						}
						hm := map[string]interface{}{}
						if h.Name != nil {
							hm["name"] = *h.Name
						}
						if h.Value != nil {
							hm["value"] = *h.Value
						}
						headers = append(headers, hm)
					}
					im["req_headers"] = headers
				}
				items = append(items, im)
			}
			em["content_templates"] = items
		}
		res = append(res, em)
	}
	return res
}

func buildNoticeContentTmplCommand(d *schema.ResourceData) *infrastore.NoticeContentTmpl {
	return &infrastore.NoticeContentTmpl{
		Name:           helper.String(d.Get("name").(string)),
		MatchingSource: helper.String(d.Get("matching_source").(string)),
		NoticeContents: expandInfrastoreNoticeContents(d.Get("notice_contents").([]interface{})),
	}
}

func resourceTencentCloudOcloudCwhistleNoticeContentTemplateCreate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cwhistle_notice_content_template.create")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	created, err := service.CreateNoticeContentTmpl(ctx, buildNoticeContentTmplCommand(d))
	if err != nil {
		return err
	}
	if created == nil || created.Id == nil || *created.Id == "" {
		return fmt.Errorf("CreateNoticeContentTmpl did not return an ID")
	}
	d.SetId(*created.Id)
	return resourceTencentCloudOcloudCwhistleNoticeContentTemplateRead(d, meta)
}

func resourceTencentCloudOcloudCwhistleNoticeContentTemplateRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cwhistle_notice_content_template.read")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	tmpl, err := service.DescribeNoticeContentTmplById(ctx, d.Id())
	if err != nil {
		return err
	}
	if tmpl == nil {
		d.SetId("")
		return nil
	}

	if tmpl.Name != nil {
		_ = d.Set("name", *tmpl.Name)
	}
	if tmpl.MatchingSource != nil {
		_ = d.Set("matching_source", *tmpl.MatchingSource)
	}
	if tmpl.TemplateSource != nil {
		_ = d.Set("template_source", int(*tmpl.TemplateSource))
	}
	if tmpl.CreatedAt != nil {
		_ = d.Set("created_at", *tmpl.CreatedAt)
	}
	if tmpl.UpdatedAt != nil {
		_ = d.Set("updated_at", *tmpl.UpdatedAt)
	}
	if tmpl.UpdatedBy != nil {
		_ = d.Set("updated_by", *tmpl.UpdatedBy)
	}
	_ = d.Set("notice_contents", flattenInfrastoreNoticeContents(tmpl.NoticeContents))
	return nil
}

func resourceTencentCloudOcloudCwhistleNoticeContentTemplateUpdate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cwhistle_notice_content_template.update")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	cmd := buildNoticeContentTmplCommand(d)
	if _, err := service.ModifyNoticeContentTmpl(ctx, d.Id(), cmd); err != nil {
		return err
	}
	return resourceTencentCloudOcloudCwhistleNoticeContentTemplateRead(d, meta)
}

func resourceTencentCloudOcloudCwhistleNoticeContentTemplateDelete(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cwhistle_notice_content_template.delete")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	return service.DeleteNoticeContentTmplById(ctx, d.Id())
}
