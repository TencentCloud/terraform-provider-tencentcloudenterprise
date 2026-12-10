---
subcategory: "TencentDB for PostgreSQL(PostgreSQL)"
layout: "tencentcloudenterprise"
page_title: "TencentCloudEnterprise: tencentcloudenterprise_postgresql_instance_network_access"
sidebar_current: "docs-tencentcloudenterprise-resource-postgresql_instance_network_access"
description: |-
  Provides a resource to create a postgresql instance network access.
---

# tencentcloudenterprise_postgresql_instance_network_access

Provides a resource to create a postgresql instance network access.

## Example Usage

```hcl
resource "tencentcloudenterprise_postgresql_instance_network_access" "example" {
  db_instance_id = "postgres-xxxxxxxx"
  vpc_id         = "vpc-xxxxxxxx"
  subnet_id      = "subnet-xxxxxxxx"
  is_assign_vip  = true
  vip            = "10.0.0.10"
}
```

## Argument Reference

The following arguments are supported:

* `db_instance_id` - (Required, String, ForceNew) Instance ID.
* `is_assign_vip` - (Required, Bool, ForceNew) Whether to assign a specific VIP (`true`) or allocate automatically (`false`).
* `subnet_id` - (Required, String, ForceNew) Subnet ID.
* `vpc_id` - (Required, String, ForceNew) Unified VPC ID.
* `vip` - (Optional, String, ForceNew) Target VIP address.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.


## Import

tencentcloudenterprise_postgresql_instance_network_access can be imported using the id, e.g.

```
PostgreSQL instance network access can be imported using the id, e.g.

```
$ terraform import tencentcloudenterprise_postgresql_instance_network_access.example postgres-xxxxxxxx#vpc-xxxxxxxx#subnet-xxxxxxxx#10.0.0.10
```
```

