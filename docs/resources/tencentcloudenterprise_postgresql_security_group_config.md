---
subcategory: "TencentDB for PostgreSQL(PostgreSQL)"
layout: "tencentcloudenterprise"
page_title: "TencentCloudEnterprise: tencentcloudenterprise_postgresql_security_group_config"
sidebar_current: "docs-tencentcloudenterprise-resource-postgresql_security_group_config"
description: |-
  Provides a resource to create a postgresql security group config.
---

# tencentcloudenterprise_postgresql_security_group_config

Provides a resource to create a postgresql security group config.

## Example Usage

```hcl
resource "tencentcloudenterprise_postgresql_security_group_config" "example" {
  db_instance_id        = "postgres-xxxxxxxx"
  security_group_id_set = ["sg-xxxxxxxx"]
}
```

## Argument Reference

The following arguments are supported:

* `db_instance_id` - (Required, String, ForceNew) Instance ID.
* `security_group_id_set` - (Required, Set: [`String`]) List of security group IDs.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.


## Import

tencentcloudenterprise_postgresql_security_group_config can be imported using the id, e.g.

```
PostgreSQL security group config can be imported using the instance id, e.g.

```
$ terraform import tencentcloudenterprise_postgresql_security_group_config.example postgres-xxxxxxxx
```
```

