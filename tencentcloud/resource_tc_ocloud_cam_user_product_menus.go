/*
Provides a resource to manage Ocloud operations-console product menu permissions for a user (via CAM v2023-10-05, operations gateway `yunapi3` only).

~> **NOTE:** On TCE operations console (`yunapi3`), `AddUserProductMenus`, `ModifyUserProductMenus`, `DeleteUserProductMenus`, and `DescribeUserProductMenus` currently have `cli_visibility=0` in gateway metadata. Confirm gateway exposure in the target TCE environment before using in automation.

# Example Usage

```hcl
resource "tencentcloudenterprise_ocloud_cam_user_product_menus" "example" {
  target_user_uin  = 100000000001
  target_user_name = "ops_cvm_viewer"

  product_menus {
    product_name = "cvm"
    uuid         = "menu-uuid-cvm"
  }
}
```

# Import

Ocloud CAM user product menus can be imported using the target user UIN, e.g.

```
$ terraform import tencentcloudenterprise_ocloud_cam_user_product_menus.example 100000000001
```
*/
package tencentcloud

import (
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	cam20231005 "terraform-provider-tencentcloudenterprise/sdk/cam/v20231005"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
	"terraform-provider-tencentcloudenterprise/tencentcloud/ratelimit"
)

const ocloudCamUserProductMenusResourceType = "tencentcloudenterprise_ocloud_cam_user_product_menus"

func init() {
	registerResourceDescriptionProvider(ocloudCamUserProductMenusResourceType, CNDescription{
		TerraformTypeCN: "运营端（Ocloud）用户产品菜单权限",
		DescriptionCN:   "提供 运营端（Ocloud）用户产品菜单权限资源（cam v2023-10-05，仅限运营端 `yunapi3`），用于按产品维度控制运营端菜单可见性。",
		AttributesCN: map[string]string{
			"target_user_uin":  "目标用户 UIN",
			"target_user_name": "目标用户名",
			"product_menus":    "产品菜单列表",
			"menu_uuids":       "当前已授权的菜单 UUID 列表",
		},
	})
}

func resourceTencentCloudOcloudCamUserProductMenus() *schema.Resource {
	return &schema.Resource{
		Create: resourceTencentCloudOcloudCamUserProductMenusCreate,
		Read:   resourceTencentCloudOcloudCamUserProductMenusRead,
		Update: resourceTencentCloudOcloudCamUserProductMenusUpdate,
		Delete: resourceTencentCloudOcloudCamUserProductMenusDelete,
		Importer: &schema.ResourceImporter{
			State: func(d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
				uin, err := strconv.ParseInt(d.Id(), 10, 64)
				if err != nil {
					return nil, fmt.Errorf("invalid target_user_uin %q: %w", d.Id(), err)
				}
				if err := d.Set("target_user_uin", int(uin)); err != nil {
					return nil, err
				}
				return []*schema.ResourceData{d}, nil
			},
		},
		Description: "Provides a resource to manage Ocloud operations-console product menu permissions for a user (operations gateway `yunapi3` only).",
		Schema: map[string]*schema.Schema{
			"target_user_uin": {
				Type:        schema.TypeInt,
				Required:    true,
				ForceNew:    true,
				Description: "Target user UIN.",
			},
			"target_user_name": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Target username.",
			},
			"product_menus": {
				Type:        schema.TypeList,
				Required:    true,
				MinItems:    1,
				Description: "Product menu items granted to the user.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"product_name": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Product name.",
						},
						"uuid": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Menu UUID.",
						},
					},
				},
			},
			"menu_uuids": {
				Type:        schema.TypeList,
				Computed:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Description: "Menu UUID list returned by DescribeUserProductMenus.",
			},
		},
	}
}

func expandCamProductMenuItems(raw []interface{}) []*cam20231005.ProductMenuItem {
	res := make([]*cam20231005.ProductMenuItem, 0, len(raw))
	for _, item := range raw {
		m := item.(map[string]interface{})
		res = append(res, &cam20231005.ProductMenuItem{
			ProductName: helper.String(m["product_name"].(string)),
			Uuid:        helper.String(m["uuid"].(string)),
		})
	}
	return res
}

func resourceTencentCloudOcloudCamUserProductMenusCreate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cam_user_product_menus.create")()

	if err := validateOcloudEndpoint(meta, ocloudCamUserProductMenusResourceType); err != nil {
		return err
	}

	client := meta.(*TencentCloudClient).apiV3Conn.UseCam20231005Client()
	uin := uint64(d.Get("target_user_uin").(int))

	request := cam20231005.NewAddUserProductMenusRequest()
	request.TargetUserUin = helper.Uint64(uin)
	if v, ok := d.GetOk("target_user_name"); ok {
		request.TargetUserName = helper.String(v.(string))
	}
	request.ProductMenus = expandCamProductMenuItems(d.Get("product_menus").([]interface{}))

	ratelimit.Check(request.GetAction())
	if _, err := client.AddUserProductMenus(request); err != nil {
		return wrapOcloudApiError(meta, ocloudCamUserProductMenusResourceType, err)
	}
	d.SetId(strconv.FormatUint(uin, 10))
	return resourceTencentCloudOcloudCamUserProductMenusRead(d, meta)
}

func resourceTencentCloudOcloudCamUserProductMenusRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cam_user_product_menus.read")()

	if err := validateOcloudEndpoint(meta, ocloudCamUserProductMenusResourceType); err != nil {
		return err
	}

	client := meta.(*TencentCloudClient).apiV3Conn.UseCam20231005Client()
	uin, err := strconv.ParseUint(d.Id(), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid target_user_uin id %q: %w", d.Id(), err)
	}

	request := cam20231005.NewDescribeUserProductMenusRequest()
	request.TargetUserUin = helper.Uint64(uin)

	ratelimit.Check(request.GetAction())
	resp, err := client.DescribeUserProductMenus(request)
	if err != nil {
		if isInfrastoreNotFound(err) {
			d.SetId("")
			return nil
		}
		return wrapOcloudApiError(meta, ocloudCamUserProductMenusResourceType, err)
	}
	if resp == nil || resp.Response == nil {
		d.SetId("")
		return nil
	}

	_ = d.Set("target_user_uin", int(uin))
	_ = d.Set("menu_uuids", helper.StringsInterfaces(resp.Response.DataList))
	return nil
}

func resourceTencentCloudOcloudCamUserProductMenusUpdate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cam_user_product_menus.update")()

	if err := validateOcloudEndpoint(meta, ocloudCamUserProductMenusResourceType); err != nil {
		return err
	}

	client := meta.(*TencentCloudClient).apiV3Conn.UseCam20231005Client()
	uin, err := strconv.ParseUint(d.Id(), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid target_user_uin id %q: %w", d.Id(), err)
	}

	request := cam20231005.NewModifyUserProductMenusRequest()
	request.TargetUserUin = helper.Uint64(uin)
	if v, ok := d.GetOk("target_user_name"); ok {
		request.TargetUserName = helper.String(v.(string))
	}
	request.ProductMenus = expandCamProductMenuItems(d.Get("product_menus").([]interface{}))

	ratelimit.Check(request.GetAction())
	if _, err := client.ModifyUserProductMenus(request); err != nil {
		return wrapOcloudApiError(meta, ocloudCamUserProductMenusResourceType, err)
	}
	return resourceTencentCloudOcloudCamUserProductMenusRead(d, meta)
}

func resourceTencentCloudOcloudCamUserProductMenusDelete(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cam_user_product_menus.delete")()

	if err := validateOcloudEndpoint(meta, ocloudCamUserProductMenusResourceType); err != nil {
		return err
	}

	client := meta.(*TencentCloudClient).apiV3Conn.UseCam20231005Client()
	uin, err := strconv.ParseUint(d.Id(), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid target_user_uin id %q: %w", d.Id(), err)
	}

	request := cam20231005.NewDeleteUserProductMenusRequest()
	request.TargetUserUin = helper.Uint64(uin)
	if v, ok := d.GetOk("target_user_name"); ok {
		request.TargetUserName = helper.String(v.(string))
	}

	ratelimit.Check(request.GetAction())
	_, err = client.DeleteUserProductMenus(request)
	if isInfrastoreNotFound(err) {
		return nil
	}
	return wrapOcloudApiError(meta, ocloudCamUserProductMenusResourceType, err)
}
