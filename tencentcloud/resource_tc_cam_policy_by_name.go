/*
Provides a resource to create a CAM policy.

# Example Usage

```hcl

	resource "tencentcloudenterprise_cam_policy_by_name" "foo" {
	  name        = "cam-policy-test"
	  document    = <<EOF

	{
	  "version": "2.0",
	  "statement": [
	    {
	      "action": [
	        "name/sts:AssumeRole"
	      ],
	      "effect": "allow",
	      "resource": [
	        "*"
	      ]
	    }
	  ]
	}

EOF

	  description = "test"
	}

```

# Import

$ terraform import tencentcloudenterprise_cam_policy_by_name.foo name
*/
package tencentcloud

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"reflect"
	"strconv"
	"strings"
	sdkErrors "terraform-provider-tencentcloudenterprise/sdk/common/errors"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	cam "terraform-provider-tencentcloudenterprise/sdk/cam/v20190116"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
)

func init() {
	registerResourceDescriptionProvider("tencentcloudenterprise_cam_policy_by_name", CNDescription{
		TerraformTypeCN: "CAM策略通过名称",
		DescriptionCN:   "提供 CAM 策略资源，允许通过策略名称来管理自定义策略。",
		AttributesCN: map[string]string{
			"name":        "策略名称",
			"document":    "策略文档",
			"description": "策略描述",
			"type":        "策略类型",
			"create_time": "创建时间",
			"update_time": "更新时间",
		},
	})
}

func resourceTencentCloudCamPolicyByName() *schema.Resource {
	return &schema.Resource{
		Create: resourceTencentCloudCamPolicyByNameCreate,
		Read:   resourceTencentCloudCamPolicyByNameRead,
		Update: resourceTencentCloudCamPolicyByNameUpdate,
		Delete: resourceTencentCloudCamPolicyByNameDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},

		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Name of CAM policy.",
			},
			"document": {
				Type:     schema.TypeString,
				Required: true,
				DiffSuppressFunc: func(k, olds, news string, d *schema.ResourceData) bool {
					var oldJson interface{}
					err := json.Unmarshal([]byte(olds), &oldJson)
					if err != nil {
						return olds == news
					}
					var newJson interface{}
					err = json.Unmarshal([]byte(news), &newJson)
					if err != nil {
						return olds == news
					}
					flag := reflect.DeepEqual(oldJson, newJson)
					return flag
				},
				Description: "Document of the CAM policy. The syntax refers to [CAM POLICY](https://intl.cloud.tencent.com/document/product/598/10604). There are some notes when using this para in terraform: 1. The elements in JSON claimed supporting two types as `string` and `array` only support type `array`; 2. Terraform does not support the `root` syntax, when it appears, it must be replaced with the uin it stands for.",
			},
			"description": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Description of the CAM policy.",
			},
			"type": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "Type of the policy strategy. Valid values: `1`, `2`.  `1` means customer strategy and `2` means preset strategy.",
			},
			"create_time": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Create time of the CAM policy.",
			},
			"update_time": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The last update time of the CAM policy.",
			},
		},
	}
}

func resourceTencentCloudCamPolicyByNameCreate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_cam_policy_by_name.create")()

	logId := getLogId(contextNil)

	name := d.Get("name").(string)
	document := d.Get("document").(string)

	camService := CamService{
		client: meta.(*TencentCloudClient).apiV3Conn,
	}
	documentErr := camService.PolicyDocumentForceCheck(document)
	if documentErr != nil {
		return documentErr
	}
	request := cam.NewCreatePolicyRequest()
	request.PolicyName = &name
	request.PolicyDocument = &document
	// TCE 3.10.0 only lists and stores the description for custom policies created with CreateMode=3.
	request.CreateMode = helper.Uint64(3)
	if v, ok := d.GetOk("description"); ok {
		request.Description = helper.String(v.(string))
	}

	var response *cam.CreatePolicyResponse
	err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
		result, e := meta.(*TencentCloudClient).apiV3Conn.UseCamClient().CreatePolicy(request)
		if e != nil {
			e = unwrapParseJsonBusinessError(e)
			if ee, ok := e.(*sdkErrors.CloudSDKError); ok {
				errCode := ee.GetCode()
				//check if read empty
				if strings.Contains(errCode, "PolicyNameInUse") {
					return resource.NonRetryableError(e)
				}
			}
			log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
				logId, request.GetAction(), request.ToJsonString(), e.Error())
			return retryError(e)
		} else {
			log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
				logId, request.GetAction(), request.ToJsonString(), result.ToJsonString())
		}
		response = result
		return nil
	})
	if err != nil {
		log.Printf("[CRITAL]%s create CAM policy failed, reason:%s\n", logId, err.Error())
		return err
	}
	if response.Response.PolicyId == nil {
		return fmt.Errorf("CAM policy id is nil")
	}
	d.SetId(name)

	//get really instance then read
	ctx := context.WithValue(context.TODO(), logIdKey, logId)

	err = resource.Retry(readRetryTimeout, func() *resource.RetryError {
		parmas := make(map[string]interface{})
		parmas["name"] = name
		instances, e := camService.DescribePoliciesByFilter(ctx, parmas)
		if e != nil {
			return retryError(e)
		}
		if len(instances) == 0 {
			return resource.RetryableError(fmt.Errorf("creation not done"))
		}
		return nil
	})
	if err != nil {
		log.Printf("[CRITAL]%s read CAM policy failed, reason:%s\n", logId, err.Error())
		return err
	}
	time.Sleep(10 * time.Second)
	return resourceTencentCloudCamPolicyByNameRead(d, meta)
}

func resourceTencentCloudCamPolicyByNameRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_cam_policy_by_name.read")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)

	policyName := d.Id()
	camService := CamService{
		client: meta.(*TencentCloudClient).apiV3Conn,
	}
	var policies []*cam.StrategyInfo
	params := make(map[string]interface{})
	params["name"] = policyName
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		var innerErr error
		policies, innerErr = camService.DescribePoliciesByFilter(ctx, params)
		if innerErr != nil {
			return retryError(innerErr, InternalError)
		}
		return nil
	})
	if err != nil {
		log.Printf("[CRITAL]%s read CAM policy failed, reason:%s\n", logId, err.Error())
		return err
	}
	if len(policies) == 0 {
		return nil
	}
	var instance *cam.GetPolicyResponse
	err = resource.Retry(readRetryTimeout, func() *resource.RetryError {
		policyId := strconv.Itoa(int(*policies[0].PolicyId))
		result, e := camService.DescribePolicyById(ctx, policyId)
		if e != nil {
			return retryError(e)
		}
		instance = result
		return nil
	})
	if err != nil {
		log.Printf("[CRITAL]%s read CAM policy failed, reason:%s\n", logId, err.Error())
		return err
	}

	if instance == nil || instance.Response == nil || instance.Response.PolicyName == nil {
		d.SetId("")
		return nil
	}

	_ = d.Set("name", *instance.Response.PolicyName)
	//document with special change rule, the `\\/` must be replaced with `/`
	_ = d.Set("document", strings.Replace(*instance.Response.PolicyDocument, "\\/", "/", -1))
	_ = d.Set("create_time", *instance.Response.AddTime)
	_ = d.Set("update_time", *instance.Response.UpdateTime)
	_ = d.Set("type", int(*instance.Response.Type))
	if instance.Response.Description != nil {
		_ = d.Set("description", *instance.Response.Description)
	}
	return nil
}

func resourceTencentCloudCamPolicyByNameUpdate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_cam_policy_by_name.update")()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)

	policyName := d.Id()
	camService := CamService{
		client: meta.(*TencentCloudClient).apiV3Conn,
	}

	// First, get the policy ID by name
	var policies []*cam.StrategyInfo
	params := make(map[string]interface{})
	params["name"] = policyName
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		var innerErr error
		policies, innerErr = camService.DescribePoliciesByFilter(ctx, params)
		if innerErr != nil {
			return retryError(innerErr, InternalError)
		}
		return nil
	})
	if err != nil {
		log.Printf("[CRITAL]%s read CAM policy failed, reason:%s\n", logId, err.Error())
		return err
	}
	if len(policies) == 0 {
		return fmt.Errorf("policy %s not found", policyName)
	}

	policyId := policies[0].PolicyId
	request := cam.NewUpdatePolicyRequest()
	request.PolicyId = policyId
	changeFlag := false

	if d.HasChange("description") {
		request.Description = helper.String(d.Get("description").(string))
		changeFlag = true

	}
	if d.HasChange("name") {
		newName := d.Get("name").(string)
		request.PolicyName = helper.String(newName)
		changeFlag = true
	}

	if d.HasChange("document") {
		document := d.Get("document").(string)
		documentErr := camService.PolicyDocumentForceCheck(document)
		if documentErr != nil {
			return documentErr
		}
		request.PolicyDocument = &document
		changeFlag = true

	}
	if changeFlag {
		err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
			response, e := meta.(*TencentCloudClient).apiV3Conn.UseCamClient().UpdatePolicy(request)

			if e != nil {
				e = unwrapParseJsonBusinessError(e)
				log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
					logId, request.GetAction(), request.ToJsonString(), e.Error())
				return retryError(e)
			} else {
				log.Printf("[DEBUG]%s api[%s] success, request body [%s], response body [%s]\n",
					logId, request.GetAction(), request.ToJsonString(), response.ToJsonString())
			}
			return nil
		})
		if err != nil {
			log.Printf("[CRITAL]%s update CAM policy description failed, reason:%s\n", logId, err.Error())
			return err
		}
	}

	return resourceTencentCloudCamPolicyByNameRead(d, meta)
}

func resourceTencentCloudCamPolicyByNameDelete(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_cam_policy_by_name.delete")()

	logId := getLogId(contextNil)
	var policies []*cam.StrategyInfo
	policyName := d.Id()
	params := make(map[string]interface{})
	params["name"] = policyName
	camService := CamService{
		client: meta.(*TencentCloudClient).apiV3Conn,
	}
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		var innerErr error
		policies, innerErr = camService.DescribePoliciesByFilter(ctx, params)
		if innerErr != nil {
			return retryError(innerErr, InternalError)
		}
		return nil
	})
	if err != nil {
		log.Printf("[CRITAL]%s read CAM policy failed, reason:%s\n", logId, err.Error())
		return err
	}
	if len(policies) == 0 {
		return nil
	}

	policyId := policies[0].PolicyId
	request := cam.NewDeletePolicyRequest()
	request.PolicyId = []*uint64{policyId}
	err = resource.Retry(writeRetryTimeout, func() *resource.RetryError {
		_, e := meta.(*TencentCloudClient).apiV3Conn.UseCamClient().DeletePolicy(request)
		if e != nil {
			e = unwrapParseJsonBusinessError(e)
			log.Printf("[CRITAL]%s reason[%s]\n", logId, e.Error())
			return retryError(e)
		}
		return nil
	})
	if err != nil {
		log.Printf("[CRITAL]%s delete CAM policy failed, reason:%s\n", logId, err.Error())
		return err
	}
	return nil
}
