---
subcategory: "TencentDB for PostgreSQL(PostgreSQL)"
layout: "tencentcloudenterprise"
page_title: "TencentCloudEnterprise: tencentcloudenterprise_postgresql_backup_plan_config"
sidebar_current: "docs-tencentcloudenterprise-resource-postgresql_backup_plan_config"
description: |-
  Provides a resource to create a postgresql backup plan config.
---

# tencentcloudenterprise_postgresql_backup_plan_config

Provides a resource to create a postgresql backup plan config.

## Example Usage

```hcl
resource "tencentcloudenterprise_postgresql_backup_plan_config" "example" {
  db_instance_id               = "postgres-xxxxxxxx"
  min_backup_start_time        = "01:00:00"
  max_backup_start_time        = "02:00:00"
  base_backup_retention_period = 7
  backup_period                = ["monday", "wednesday", "friday"]
}
```

## Argument Reference

The following arguments are supported:

* `db_instance_id` - (Required, String, ForceNew) Instance ID.
* `backup_period` - (Optional, Set: [`String`]) Backup cycle using lowercase weekday names, e.g. `monday`, `tuesday`.
* `base_backup_retention_period` - (Optional, Int) Backup retention period in days.
* `max_backup_start_time` - (Optional, String) Latest time to start a backup.
* `min_backup_start_time` - (Optional, String) Earliest time to start a backup.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.


## Import

tencentcloudenterprise_postgresql_backup_plan_config can be imported using the id, e.g.

```
PostgreSQL backup plan config can be imported using the instance id, e.g.

```
$ terraform import tencentcloudenterprise_postgresql_backup_plan_config.example postgres-xxxxxxxx
```
```

