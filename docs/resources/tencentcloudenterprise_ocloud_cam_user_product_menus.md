---
subcategory: "Ocloud - CAM (Operations Console)"
layout: "tencentcloudenterprise"
page_title: "TencentCloudEnterprise: tencentcloudenterprise_ocloud_cam_user_product_menus"
sidebar_current: "docs-tencentcloudenterprise-resource-ocloud_cam_user_product_menus"
description: |-
  Provides a resource to manage Ocloud operations-console product menu permissions for a user (via CAM v2023-10-05, operations gateway `yunapi3` only).
---

# tencentcloudenterprise_ocloud_cam_user_product_menus

Provides a resource to manage Ocloud operations-console product menu permissions for a user (via CAM v2023-10-05, operations gateway `yunapi3` only).

~> **NOTE:** On TCE operations console (`yunapi3`), `AddUserProductMenus`, `ModifyUserProductMenus`, `DeleteUserProductMenus`, and `DescribeUserProductMenus` currently have `cli_visibility=0` in gateway metadata. Confirm gateway exposure in the target TCE environment before using in automation.

## Example Usage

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

## Argument Reference

The following arguments are supported:

* `product_menus` - (Required, List) Product menu items granted to the user.
* `target_user_uin` - (Required, Int, ForceNew) Target user UIN.
* `target_user_name` - (Optional, String) Target username.

The `product_menus` object supports the following:

* `product_name` - (Required, String) Product name.
* `uuid` - (Required, String) Menu UUID.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.
* `menu_uuids` - Menu UUID list returned by DescribeUserProductMenus.

## Import

tencentcloudenterprise_ocloud_cam_user_product_menus can be imported using the id, e.g.

```
Ocloud CAM user product menus can be imported using the target user UIN, e.g.

```
$ terraform import tencentcloudenterprise_ocloud_cam_user_product_menus.example 100000000001
```
```

