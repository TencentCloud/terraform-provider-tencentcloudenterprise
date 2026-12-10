---
subcategory: "TencentDB for PostgreSQL(PostgreSQL)"
layout: "tencentcloudenterprise"
page_title: "TencentCloudEnterprise: tencentcloudenterprise_postgresql_instance_ha_config"
sidebar_current: "docs-tencentcloudenterprise-resource-postgresql_instance_ha_config"
description: |-
  Provides a resource to create a postgresql instance ha config.
---

# tencentcloudenterprise_postgresql_instance_ha_config

Provides a resource to create a postgresql instance ha config.

## Example Usage

```hcl
resource "tencentcloudenterprise_postgresql_instance_ha_config" "example" {
  instance_id              = "postgres-xxxxxxxx"
  sync_mode                = "Semi-sync"
  max_standby_latency      = 10737418240
  max_standby_lag          = 10
  max_sync_standby_latency = 52428800
  max_sync_standby_lag     = 5
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, String, ForceNew) Instance ID.
* `max_standby_lag` - (Required, Int) Maximum standby lag in seconds.
* `max_standby_latency` - (Required, Int) Maximum standby latency in bytes.
* `sync_mode` - (Required, String) Master-slave replication mode. Valid values: `Async`, `Semi-sync`.
* `max_sync_standby_lag` - (Optional, Int) Maximum synchronous standby lag in seconds.
* `max_sync_standby_latency` - (Optional, Int) Maximum synchronous standby latency in bytes.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.


## Import

tencentcloudenterprise_postgresql_instance_ha_config can be imported using the id, e.g.

```
PostgreSQL instance HA config can be imported using the instance id, e.g.

```
$ terraform import tencentcloudenterprise_postgresql_instance_ha_config.example postgres-xxxxxxxx
```
```

