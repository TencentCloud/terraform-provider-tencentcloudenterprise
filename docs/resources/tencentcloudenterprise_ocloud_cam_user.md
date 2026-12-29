---
subcategory: "Ocloud - CAM (Operations Console)"
layout: "tencentcloudenterprise"
page_title: "TencentCloudEnterprise: tencentcloudenterprise_ocloud_cam_user"
sidebar_current: "docs-tencentcloudenterprise-resource-ocloud_cam_user"
description: |-
  Provides a resource to manage a Ocloud operations-console sub-user (operations gateway `yunapi3` only).
---

# tencentcloudenterprise_ocloud_cam_user

Provides a resource to manage a Ocloud operations-console sub-user (operations gateway `yunapi3` only).

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `name` - (Required, String, ForceNew) Name of the Ocloud CAM sub-user.
* `console_login` - (Optional, Bool) Indicate whether the Ocloud CAM sub-user can login to the operations console.
* `country_code` - (Optional, String) Country code of the phone number, for example: '86'.
* `email` - (Optional, String) Email of the Ocloud CAM sub-user.
* `force_delete` - (Optional, Bool) Indicate whether to force delete the Ocloud CAM sub-user. Default is false.
* `need_reset_password` - (Optional, Bool) Indicate whether the Ocloud CAM sub-user needs to reset the password on first login.
* `password` - (Optional, String) The password of the Ocloud CAM sub-user. Only required when `console_login` is true. If not set, a random password will be automatically generated.
* `phone_num` - (Optional, String) Phone number of the Ocloud CAM sub-user.
* `remark` - (Optional, String) Remark of the Ocloud CAM sub-user.
* `use_api` - (Optional, Bool) Indicate whether to generate API secret keys or not.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.
* `secret_id` - Secret ID of the Ocloud CAM sub-user.
* `secret_key` - Secret key of the Ocloud CAM sub-user.
* `uid` - UID of the Ocloud CAM sub-user.
* `uin` - UIN of the Ocloud CAM sub-user.

## Import

tencentcloudenterprise_ocloud_cam_user can be imported using the id, e.g.

```
Ocloud CAM user can be imported using the user name, e.g.

```
$ terraform import tencentcloudenterprise_ocloud_cam_user.example ocloud-ops-user
```
```

