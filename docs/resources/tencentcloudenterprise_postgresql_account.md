---
subcategory: "TencentDB for PostgreSQL(PostgreSQL)"
layout: "tencentcloudenterprise"
page_title: "TencentCloudEnterprise: tencentcloudenterprise_postgresql_account"
sidebar_current: "docs-tencentcloudenterprise-resource-postgresql_account"
description: |-
  Provides a resource to create a postgresql account.
---

# tencentcloudenterprise_postgresql_account

Provides a resource to create a postgresql account.

## Example Usage

```hcl
resource "tencentcloudenterprise_postgresql_account" "example" {
  db_instance_id = "postgres-xxxxxxxx"
  user_name      = "tf_user"
  password       = "Example@123456"
  type           = "normal"
  remark         = "tf test account"
}
```

## Argument Reference

The following arguments are supported:

* `db_instance_id` - (Required, String, ForceNew) Instance ID.
* `password` - (Required, String) Account password.
* `type` - (Required, String, ForceNew) Account type. Valid values: `normal`, `tencentDBSuper`.
* `user_name` - (Required, String, ForceNew) Account username.
* `lock_status` - (Optional, Bool) Whether to lock the account. `true`: locked, `false`: unlocked.
* `open_cam` - (Optional, Bool, ForceNew) Whether CAM authentication is enabled.
* `remark` - (Optional, String) Account remark.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.


## Import

tencentcloudenterprise_postgresql_account can be imported using the id, e.g.

```
PostgreSQL account can be imported using the id, e.g.

```
$ terraform import tencentcloudenterprise_postgresql_account.example postgres-xxxxxxxx#tf_user
```
```

