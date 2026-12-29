/*
Provides a resource to manage a Ocloud operations-console sub-user (operations gateway `yunapi3` only).

# Example Usage

```hcl
resource "tencentcloudenterprise_ocloud_cam_user" "example" {
  name                = "ocloud-ops-user"
  remark              = "operations user"
  console_login       = true
  use_api             = true
  need_reset_password = true
  phone_num           = "13800138000"
  country_code        = "86"
  email               = "ocloud-ops-user@example.com"
  force_delete        = true
}
```

# Import

Ocloud CAM user can be imported using the user name, e.g.

```
$ terraform import tencentcloudenterprise_ocloud_cam_user.example ocloud-ops-user
```
*/
package tencentcloud

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	cam "terraform-provider-tencentcloudenterprise/sdk/cam/v20190116"
	sdkErrors "terraform-provider-tencentcloudenterprise/sdk/common/errors"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
)

const ocloudCamUserResourceType = "tencentcloudenterprise_ocloud_cam_user"

func init() {
	registerResourceDescriptionProvider(ocloudCamUserResourceType, CNDescription{
		TerraformTypeCN: "运营端（Ocloud）子用户",
		DescriptionCN:   "提供 运营端（Ocloud）子用户资源（仅限运营端 `yunapi3`），用于创建和管理运营端子账号。",
		AttributesCN: map[string]string{
			"name":                "子账号名称",
			"remark":              "备注",
			"force_delete":        "是否强制删除",
			"use_api":             "是否生成 API 密钥",
			"console_login":       "是否允许登录控制台",
			"password":            "密码",
			"need_reset_password": "登录是否需要重置密码",
			"phone_num":           "手机号码",
			"country_code":        "国家代码",
			"email":               "邮箱",
			"uin":                 "帐号 UIN",
			"uid":                 "子用户 UID",
			"secret_id":           "密钥 ID",
			"secret_key":          "密钥 Key",
		},
	})
}

func resourceTencentCloudOcloudCamUser() *schema.Resource {
	return &schema.Resource{
		Create: resourceTencentCloudOcloudCamUserCreate,
		Read:   resourceTencentCloudOcloudCamUserRead,
		Update: resourceTencentCloudOcloudCamUserUpdate,
		Delete: resourceTencentCloudOcloudCamUserDelete,
		Importer: &schema.ResourceImporter{
			State: helper.ImportWithDefaultValue(map[string]interface{}{
				"remark":              "",
				"force_delete":        false,
				"use_api":             true,
				"console_login":       false,
				"need_reset_password": true,
			}),
		},
		Description: "Provides a resource to manage a Ocloud operations-console sub-user (operations gateway `yunapi3` only).",
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				ForceNew:    true,
				Required:    true,
				Description: "Name of the Ocloud CAM sub-user.",
			},
			"remark": {
				Type:        schema.TypeString,
				Optional:    true,
				Default:     "",
				Description: "Remark of the Ocloud CAM sub-user.",
			},
			"force_delete": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Indicate whether to force delete the Ocloud CAM sub-user. Default is false.",
			},
			"use_api": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
				Description: "Indicate whether to generate API secret keys or not.",
			},
			"console_login": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Indicate whether the Ocloud CAM sub-user can login to the operations console.",
			},
			"password": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				Sensitive:    true,
				ValidateFunc: validateAsConfigPassword,
				Description:  "The password of the Ocloud CAM sub-user. Only required when `console_login` is true. If not set, a random password will be automatically generated.",
			},
			"need_reset_password": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
				Description: "Indicate whether the Ocloud CAM sub-user needs to reset the password on first login.",
			},
			"phone_num": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Phone number of the Ocloud CAM sub-user.",
			},
			"country_code": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "Country code of the phone number, for example: '86'.",
			},
			"email": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Email of the Ocloud CAM sub-user.",
			},
			"uin": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "UIN of the Ocloud CAM sub-user.",
			},
			"secret_key": {
				Type:        schema.TypeString,
				Computed:    true,
				Sensitive:   true,
				Description: "Secret key of the Ocloud CAM sub-user.",
			},
			"secret_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Sensitive:   true,
				Description: "Secret ID of the Ocloud CAM sub-user.",
			},
			"uid": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "UID of the Ocloud CAM sub-user.",
			},
		},
	}
}

func resourceTencentCloudOcloudCamUserCreate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cam_user.create")()

	if err := validateOcloudEndpoint(meta, ocloudCamUserResourceType); err != nil {
		return err
	}

	logId := getLogId(contextNil)

	boolToStr := func(b bool) string {
		if b {
			return "1"
		}
		return "0"
	}

	request := cam.NewAddSubAccountRequest()
	user := &cam.UserInfo{
		Name:       helper.String(d.Get("name").(string)),
		Remark:     helper.String(d.Get("remark").(string)),
		SystemType: helper.String("SubAccount"),
	}
	if v, ok := d.GetOk("phone_num"); ok {
		user.PhoneNum = helper.String(v.(string))
	}
	if v, ok := d.GetOk("country_code"); ok {
		user.CountryCode = helper.String(v.(string))
	}
	if v, ok := d.GetOk("email"); ok {
		user.Email = helper.String(v.(string))
	}

	detail := &cam.AccountDetail{
		UseApi:            helper.String(boolToStr(d.Get("use_api").(bool))),
		ConsoleLogin:      helper.String(boolToStr(d.Get("console_login").(bool))),
		NeedResetPassword: helper.String(boolToStr(d.Get("need_reset_password").(bool))),
	}
	if v, ok := d.GetOk("password"); ok {
		detail.Password = helper.String(v.(string))
	}
	user.Detail = detail
	user.CanLogin = helper.String(boolToStr(d.Get("console_login").(bool)))

	request.UserInfo = []*cam.UserInfo{user}
	request.FromAPI = helper.Int64(1)
	request.Lang = helper.String("zh-CN")

	var response *cam.AddSubAccountResponse
	err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
		result, e := meta.(*TencentCloudClient).apiV3Conn.UseCamClient().AddSubAccount(request)
		if e != nil {
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), e.Error())
			if ee, ok := e.(*sdkErrors.CloudSDKError); ok && strings.Contains(ee.GetCode(), "SubUserNameInUse") {
				return resource.NonRetryableError(e)
			}
			return retryError(e)
		}
		response = result
		return nil
	})
	if err != nil {
		return wrapOcloudApiError(meta, ocloudCamUserResourceType, err)
	}
	if response == nil || response.Response == nil || len(response.Response.SubAccounts) == 0 || response.Response.SubAccounts[0].Name == nil {
		return fmt.Errorf("[CHECK][Ocloud CAM sub account][Create] response missing SubAccounts")
	}

	sub := response.Response.SubAccounts[0]
	d.SetId(*sub.Name)
	if sub.SecretKey != nil {
		_ = d.Set("secret_key", *sub.SecretKey)
	}
	if sub.Password != nil {
		_ = d.Set("password", *sub.Password)
	}
	if sub.SecretId != nil {
		_ = d.Set("secret_id", *sub.SecretId)
	}

	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	camService := CamService{client: meta.(*TencentCloudClient).apiV3Conn}
	err = resource.Retry(readRetryTimeout, func() *resource.RetryError {
		instance, e := camService.DescribeUserById(ctx, *sub.Name)
		if e != nil {
			return retryError(e)
		}
		if instance == nil {
			return resource.RetryableError(fmt.Errorf("creation not done"))
		}
		return nil
	})
	if err != nil {
		return wrapOcloudApiError(meta, ocloudCamUserResourceType, err)
	}

	time.Sleep(10 * time.Second)
	return resourceTencentCloudOcloudCamUserRead(d, meta)
}

func resourceTencentCloudOcloudCamUserRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cam_user.read")()
	defer inconsistentCheck(d, meta)()

	if err := validateOcloudEndpoint(meta, ocloudCamUserResourceType); err != nil {
		return err
	}

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)

	deleteForce := false
	if v, ok := d.GetOkExists("force_delete"); ok {
		deleteForce = v.(bool)
		_ = d.Set("force_delete", deleteForce)
	}

	userId := d.Id()
	camService := CamService{client: meta.(*TencentCloudClient).apiV3Conn}
	var instance *cam.SubAccountFilter
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		result, e := camService.DescribeUserById(ctx, userId)
		if e != nil {
			return retryError(e)
		}
		instance = result
		return nil
	})
	if err != nil {
		return wrapOcloudApiError(meta, ocloudCamUserResourceType, err)
	}

	if instance == nil || instance.Uid == nil {
		d.SetId("")
		return nil
	}

	_ = d.Set("name", userId)
	_ = d.Set("uin", int(*instance.Uin))
	_ = d.Set("uid", int(*instance.Uid))
	_ = d.Set("remark", instance.Remark)
	_ = d.Set("phone_num", instance.PhoneNum)
	_ = d.Set("country_code", instance.CountryCode)
	_ = d.Set("email", instance.Email)
	if instance.ConsoleLogin != nil && int(*instance.ConsoleLogin) == 0 {
		_ = d.Set("console_login", false)
	} else if instance.ConsoleLogin != nil && int(*instance.ConsoleLogin) == 1 {
		_ = d.Set("console_login", true)
	}

	return nil
}

func resourceTencentCloudOcloudCamUserUpdate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cam_user.update")()

	if err := validateOcloudEndpoint(meta, ocloudCamUserResourceType); err != nil {
		return err
	}

	logId := getLogId(contextNil)
	userId := d.Id()

	boolToStr := func(b bool) string {
		if b {
			return "1"
		}
		return "0"
	}

	var updateAttrs []string
	info := &cam.SubAccountInfo{
		Name:       &userId,
		SystemType: helper.String("SubAccount"),
	}

	if d.HasChange("remark") {
		info.Remark = helper.String(d.Get("remark").(string))
		updateAttrs = append(updateAttrs, "remark")
	}
	if d.HasChange("console_login") {
		info.ConsoleLogin = helper.String(boolToStr(d.Get("console_login").(bool)))
		info.CanLogin = helper.String(boolToStr(d.Get("console_login").(bool)))
		updateAttrs = append(updateAttrs, "console_login")
	}
	if d.HasChange("password") {
		info.Password = helper.String(d.Get("password").(string))
		updateAttrs = append(updateAttrs, "password")
	}
	if d.HasChange("need_reset_password") {
		info.NeedResetPassword = helper.String(boolToStr(d.Get("need_reset_password").(bool)))
		updateAttrs = append(updateAttrs, "need_reset_password")
	}
	if d.HasChange("phone_num") || d.HasChange("country_code") {
		info.PhoneNum = helper.String(d.Get("phone_num").(string))
		info.CountryCode = helper.String(d.Get("country_code").(string))
		updateAttrs = append(updateAttrs, "phone_num", "country_code")
	}
	if d.HasChange("email") {
		info.Email = helper.String(d.Get("email").(string))
		updateAttrs = append(updateAttrs, "email")
	}

	if len(updateAttrs) > 0 {
		request := cam.NewUpdateSubAccountRequest()
		updateType := int64(4)
		request.UpdateType = &updateType
		request.InWhiteList = helper.Int64(1)
		request.UserInfo = []*cam.SubAccountInfo{info}

		err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
			_, e := meta.(*TencentCloudClient).apiV3Conn.UseCamClient().UpdateSubAccount(request)
			if e != nil {
				log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
					logId, request.GetAction(), request.ToJsonString(), e.Error())
				return retryError(e)
			}
			return nil
		})
		if err != nil {
			return wrapOcloudApiError(meta, ocloudCamUserResourceType, err)
		}
	}

	return resourceTencentCloudOcloudCamUserRead(d, meta)
}

func resourceTencentCloudOcloudCamUserDelete(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cam_user.delete")()

	if err := validateOcloudEndpoint(meta, ocloudCamUserResourceType); err != nil {
		return err
	}

	logId := getLogId(contextNil)
	userId := d.Id()
	ctx := context.WithValue(context.TODO(), logIdKey, logId)

	camService := CamService{client: meta.(*TencentCloudClient).apiV3Conn}
	var instance *cam.SubAccountFilter
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		result, e := camService.DescribeUserById(ctx, userId)
		if e != nil {
			return retryError(e)
		}
		instance = result
		return nil
	})
	if err != nil {
		return wrapOcloudApiError(meta, ocloudCamUserResourceType, err)
	}
	if instance == nil || instance.Uid == nil || instance.Uin == nil {
		d.SetId("")
		return nil
	}

	uinfo := &cam.GroupUidUinInfo{
		Uid:     instance.Uid,
		Uin:     instance.Uin,
		GroupId: helper.Int64(-1),
	}

	request := cam.NewDeleteSubAccountRequest()
	request.UserInfo = []*cam.GroupUidUinInfo{uinfo}
	request.FromAPI = helper.Uint64(1)
	request.Lang = helper.String("zh-CN")

	err = resource.Retry(writeRetryTimeout, func() *resource.RetryError {
		_, e := meta.(*TencentCloudClient).apiV3Conn.UseCamClient().DeleteSubAccount(request)
		if e != nil {
			log.Printf("[CRITAL]%s reason[%s]\n", logId, e.Error())
			return retryError(e)
		}
		return nil
	})
	return wrapOcloudApiError(meta, ocloudCamUserResourceType, err)
}
