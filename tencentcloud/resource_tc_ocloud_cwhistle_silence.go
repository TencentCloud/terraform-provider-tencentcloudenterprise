/*
Provides a resource to create and manage an OSP CWhistle (infrastore) alarm silence rule.

# Example Usage

```hcl
resource "tencentcloudenterprise_ocloud_cwhistle_silence" "example" {
  name      = "tf-example-silence"
  product   = "cvm"
  starts_at = "2026-12-29T00:00:00Z"
  ends_at   = "2026-12-29T02:00:00Z"
  comment   = "Maintenance window"
}
```

# Import

Infrastore silence can be imported using its numeric id, e.g.

```
$ terraform import tencentcloudenterprise_ocloud_cwhistle_silence.example 123
```
*/
package tencentcloud

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	infrastore "terraform-provider-tencentcloudenterprise/sdk/infrastore/v20200630"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
)

func init() {
	registerResourceDescriptionProvider("tencentcloudenterprise_ocloud_cwhistle_silence", CNDescription{
		TerraformTypeCN: "云哨（CWhistle）告警屏蔽",
		DescriptionCN:   "提供 OSP 云哨（infrastore）告警屏蔽规则资源，用于创建、更新及删除告警屏蔽任务（仅限运营端 `yunapi3`）。",
		AttributesCN: map[string]string{
			"name":       "屏蔽规则名称",
			"level":      "屏蔽级别",
			"starts_at":  "屏蔽开始时间（ISO8601）",
			"ends_at":    "屏蔽结束时间（ISO8601）",
			"product":    "归属产品",
			"comment":    "备注",
			"updater":    "自定义变更人员",
			"extension":  "扩展字段 JSON",
			"org_id":     "租户 ID，恒定为 1",
			"objects":    "屏蔽对象匹配条件列表",
			"labels":     "屏蔽策略与规则信息列表",
			"silence_id": "屏蔽规则 ID",
			"version":    "乐观锁版本",
			"effective":  "是否生效中（active/pending/expired）",
			"created":    "创建时间",
			"updated":    "更新时间",
		},
	})
}

func resourceTencentCloudOcloudCwhistleSilence() *schema.Resource {
	pairSchema := &schema.Resource{
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "ID or name key.",
			},
			"value": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Display value.",
			},
		},
	}

	return wrapOcloudResource(&schema.Resource{
		Create: resourceTencentCloudOcloudCwhistleSilenceCreate,
		Read:   resourceTencentCloudOcloudCwhistleSilenceRead,
		Update: resourceTencentCloudOcloudCwhistleSilenceUpdate,
		Delete: resourceTencentCloudOcloudCwhistleSilenceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Description: "Provides a resource to create and manage an OSP CWhistle (infrastore) alarm silence rule.",
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Silence rule name.",
			},
			"level": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Silence level.",
			},
			"starts_at": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Start time in ISO8601 format.",
			},
			"ends_at": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "End time in ISO8601 format.",
			},
			"product": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Associated product name.",
			},
			"comment": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Comment.",
			},
			"updater": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "Custom updater usernames (comma-separated).",
			},
			"extension": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Extension JSON string.",
			},
			"org_id": {
				Type:        schema.TypeInt,
				Optional:    true,
				Default:     1,
				Description: "Organization ID (constant `1`).",
			},
			"objects": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Target object label matchers.",
				Elem:        infrastoreMatcherSchema(),
			},
			"labels": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Target rule groups and rules to silence.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"class": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Rule classification (e.g. `metric`, `log`).",
						},
						"group": {
							Type:        schema.TypeList,
							Required:    true,
							MaxItems:    1,
							Description: "Rule group identifier.",
							Elem:        pairSchema,
						},
						"rules": {
							Type:        schema.TypeList,
							Optional:    true,
							Description: "Specific rules under the group to silence.",
							Elem:        pairSchema,
						},
					},
				},
			},
			"silence_id": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "Numeric ID of the silence rule.",
			},
			"version": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "Optimistic locking version.",
			},
			"effective": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Effective state (`active`, `pending`, `expired`).",
			},
			"created": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Creation timestamp.",
			},
			"updated": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Last update timestamp.",
			},
		},
	}, "tencentcloudenterprise_ocloud_cwhistle_silence", "Provides a resource to create and manage an OSP CWhistle (infrastore) alarm silence rule (operations gateway `yunapi3` only).")
}

func expandInfrastoreSilenceGroups(raw []interface{}) []*infrastore.SilenceGroup {
	if len(raw) == 0 {
		return nil
	}
	res := make([]*infrastore.SilenceGroup, 0, len(raw))
	for _, item := range raw {
		m := item.(map[string]interface{})
		sg := &infrastore.SilenceGroup{}
		if v, ok := m["class"].(string); ok && v != "" {
			sg.Class = helper.String(v)
		}
		if gList, ok := m["group"].([]interface{}); ok && len(gList) > 0 {
			gm := gList[0].(map[string]interface{})
			sg.Group = &infrastore.SilenceLabelPair{
				Name:  helper.String(gm["name"].(string)),
				Value: helper.String(gm["value"].(string)),
			}
		}
		if rList, ok := m["rules"].([]interface{}); ok && len(rList) > 0 {
			rules := make([]*infrastore.SilenceLabelPair, 0, len(rList))
			for _, ri := range rList {
				rm := ri.(map[string]interface{})
				rules = append(rules, &infrastore.SilenceLabelPair{
					Name:  helper.String(rm["name"].(string)),
					Value: helper.String(rm["value"].(string)),
				})
			}
			sg.Rules = rules
		}
		res = append(res, sg)
	}
	return res
}

func flattenInfrastoreSilenceGroups(items []*infrastore.SilenceGroup) []map[string]interface{} {
	if len(items) == 0 {
		return nil
	}
	res := make([]map[string]interface{}, 0, len(items))
	for _, it := range items {
		if it == nil {
			continue
		}
		m := map[string]interface{}{}
		if it.Class != nil {
			m["class"] = *it.Class
		}
		if it.Group != nil {
			gm := map[string]interface{}{}
			if it.Group.Name != nil {
				gm["name"] = *it.Group.Name
			}
			if it.Group.Value != nil {
				gm["value"] = *it.Group.Value
			}
			m["group"] = []map[string]interface{}{gm}
		}
		if len(it.Rules) > 0 {
			rules := make([]map[string]interface{}, 0, len(it.Rules))
			for _, r := range it.Rules {
				if r == nil {
					continue
				}
				rm := map[string]interface{}{}
				if r.Name != nil {
					rm["name"] = *r.Name
				}
				if r.Value != nil {
					rm["value"] = *r.Value
				}
				rules = append(rules, rm)
			}
			m["rules"] = rules
		}
		res = append(res, m)
	}
	return res
}

func buildInfrastoreSilenceCommand(d *schema.ResourceData, id int64, version int64) *infrastore.CreateOrUpdateSilence {
	cmd := &infrastore.CreateOrUpdateSilence{
		Id:       helper.Int64(id),
		Version:  helper.Int64(version),
		Name:     helper.String(d.Get("name").(string)),
		StartsAt: helper.String(d.Get("starts_at").(string)),
		EndsAt:   helper.String(d.Get("ends_at").(string)),
		Product:  helper.String(d.Get("product").(string)),
		OrgId:    helper.Int64(int64(d.Get("org_id").(int))),
	}
	if v, ok := d.GetOk("level"); ok {
		cmd.Level = helper.String(v.(string))
	}
	if v, ok := d.GetOk("comment"); ok {
		cmd.Comment = helper.String(v.(string))
	}
	if v, ok := d.GetOk("updater"); ok {
		cmd.Updater = helper.String(v.(string))
	}
	if v, ok := d.GetOk("extension"); ok {
		cmd.Extension = helper.String(v.(string))
	}
	if v, ok := d.GetOk("objects"); ok {
		cmd.Objects = expandInfrastoreMatchers(v.([]interface{}))
	}
	if v, ok := d.GetOk("labels"); ok {
		cmd.Labels = expandInfrastoreSilenceGroups(v.([]interface{}))
	}
	return cmd
}

func resourceTencentCloudOcloudCwhistleSilenceCreate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cwhistle_silence.create")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	cmd := buildInfrastoreSilenceCommand(d, 0, 0)
	created, err := service.CreateSilence(ctx, cmd)
	if err != nil {
		return err
	}
	if created == nil || created.Id == nil {
		return fmt.Errorf("CreateSilence did not return an ID")
	}
	d.SetId(strconv.FormatInt(*created.Id, 10))
	return resourceTencentCloudOcloudCwhistleSilenceRead(d, meta)
}

func resourceTencentCloudOcloudCwhistleSilenceRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cwhistle_silence.read")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	silence, err := service.DescribeSilenceById(ctx, d.Id())
	if err != nil {
		return err
	}
	if silence == nil {
		d.SetId("")
		return nil
	}

	if silence.Id != nil {
		_ = d.Set("silence_id", int(*silence.Id))
	}
	if silence.Name != nil {
		_ = d.Set("name", *silence.Name)
	}
	if silence.Level != nil {
		_ = d.Set("level", *silence.Level)
	}
	if silence.StartsAt != nil {
		_ = d.Set("starts_at", *silence.StartsAt)
	}
	if silence.EndsAt != nil {
		_ = d.Set("ends_at", *silence.EndsAt)
	}
	if silence.Product != nil {
		_ = d.Set("product", *silence.Product)
	}
	if silence.Comment != nil {
		_ = d.Set("comment", *silence.Comment)
	}
	if silence.Updater != nil {
		_ = d.Set("updater", *silence.Updater)
	}
	if silence.Extension != nil {
		_ = d.Set("extension", *silence.Extension)
	}
	if silence.OrgId != nil {
		_ = d.Set("org_id", int(*silence.OrgId))
	}
	if silence.Version != nil {
		_ = d.Set("version", int(*silence.Version))
	}
	if silence.Effective != nil {
		_ = d.Set("effective", *silence.Effective)
	}
	if silence.Created != nil {
		_ = d.Set("created", *silence.Created)
	}
	if silence.Updated != nil {
		_ = d.Set("updated", *silence.Updated)
	}
	_ = d.Set("objects", flattenInfrastoreMatchers(silence.Objects))
	_ = d.Set("labels", flattenInfrastoreSilenceGroups(silence.Labels))
	return nil
}

func resourceTencentCloudOcloudCwhistleSilenceUpdate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cwhistle_silence.update")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	id, err := strconv.ParseInt(d.Id(), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid silence id %q: %w", d.Id(), err)
	}

	current, err := service.DescribeSilenceById(ctx, d.Id())
	if err != nil {
		return err
	}
	if current == nil {
		return fmt.Errorf("silence %s not found", d.Id())
	}
	var currentVersion int64
	if current.Version != nil {
		currentVersion = *current.Version
	}

	cmd := buildInfrastoreSilenceCommand(d, id, currentVersion)
	if _, err := service.UpdateSilence(ctx, d.Id(), cmd); err != nil {
		return err
	}
	return resourceTencentCloudOcloudCwhistleSilenceRead(d, meta)
}

func resourceTencentCloudOcloudCwhistleSilenceDelete(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cwhistle_silence.delete")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := InfrastoreService{client: meta.(*TencentCloudClient).apiV3Conn}

	return service.DeleteSilenceById(ctx, d.Id())
}
