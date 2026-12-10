---
subcategory: "TencentDB for PostgreSQL(PostgreSQL)"
layout: "tencentcloudenterprise"
page_title: "TencentCloudEnterprise: tencentcloudenterprise_postgresql_instance"
sidebar_current: "docs-tencentcloudenterprise-resource-postgresql_instance"
description: |-
  Provides a PostgreSQL instance resource.
---

# tencentcloudenterprise_postgresql_instance

Provides a PostgreSQL instance resource.

## Example Usage

```hcl
resource "tencentcloudenterprise_postgresql_instance" "example" {
  name              = "tf-pg-example"
  availability_zone = "ap-beijing-1"
  charge_type       = "POSTPAID_BY_HOUR"
  vpc_id            = "vpc-xxxxxxxx"
  subnet_id         = "subnet-xxxxxxxx"
  db_major_version  = "15"
  db_engine         = "postgresql"
  storage_type      = "CLOUD_TCS"
  root_user         = "root"
  root_password     = "Example@123456"
  charset           = "UTF8"
  memory            = 2
  cpu               = 1
  storage           = 20
}
```

## Argument Reference

The following arguments are supported:

* `availability_zone` - (Required, String, ForceNew) Availability zone.
* `memory` - (Required, Int) Memory size in GB.
* `name` - (Required, String) Name of the postgresql instance.
* `root_password` - (Required, String) Root account password.
* `storage` - (Required, Int) Storage size in GB (step 10GB).
* `auto_renew_flag` - (Optional, Int) Auto renew flag. `0`: disabled, `1`: enabled.
* `category` - (Optional, String, ForceNew) Instance category. Valid values: `Basic`, `HighAvailability`, `Cluster`.
* `charge_type` - (Optional, String) Pay type of the postgresql instance. Valid values: `POSTPAID_BY_HOUR`, `PREPAID`. Default is `POSTPAID_BY_HOUR`.
* `charset` - (Optional, String, ForceNew) Database charset. Valid values: `UTF8`, `LATIN1`. Default is `UTF8`.
* `cpu` - (Optional, Int) CPU core count.
* `db_engine` - (Optional, String, ForceNew) Database engine. Valid values: `postgresql`, `mssql_compatible`. Default is `postgresql`.
* `db_kernel_version` - (Optional, String) PostgreSQL kernel version. Can be upgraded in-place.
* `db_major_version` - (Optional, String, ForceNew) PostgreSQL major version, such as `13`, `14`, `15`.
* `db_node_set` - (Optional, List) Node deployment configuration.
* `deletion_protection` - (Optional, Bool) Whether deletion protection is enabled.
* `engine_version` - (Optional, String, ForceNew) Community version of PostgreSQL.
* `kms_key_id` - (Optional, String, ForceNew) KMS key ID for TDE.
* `kms_region` - (Optional, String, ForceNew) KMS region for TDE.
* `need_support_ipv6` - (Optional, Int, ForceNew) Whether to support IPv6. `0`: no, `1`: yes.
* `need_support_tde` - (Optional, Int, ForceNew) Whether to enable TDE encryption. `0`: no, `1`: yes.
* `period` - (Optional, Int) Purchase duration in months. For postpaid instances, value is `1`.
* `platform_project_id` - (Optional, String) TCE platform project ID.
* `project_id` - (Optional, Int) Project ID, default value is `0`.
* `root_user` - (Optional, String, ForceNew) Root account username (1-16 chars, cannot be `postgres` or start with `pg_`). Default is `root`.
* `security_groups` - (Optional, Set: [`String`]) Security group IDs.
* `spec_code` - (Optional, String, ForceNew) Sellable specification code. If omitted, it will be resolved automatically via `DescribeClasses` matching `memory` and `cpu`.
* `storage_type` - (Optional, String, ForceNew) Instance storage type. In TCE private cloud, only `CLOUD_TCS` is supported.
* `subnet_id` - (Optional, String, ForceNew) ID of subnet.
* `switch_end_time` - (Optional, String) Switch window end time (HH:MM:SS) when `wait_switch` is `1`.
* `switch_start_time` - (Optional, String) Switch window start time (HH:MM:SS) when `wait_switch` is `1`.
* `sync_mode` - (Optional, String, ForceNew) Master-slave replication mode. Valid values: `Async`, `Semi-sync`.
* `tags` - (Optional, Map) Tags of the postgresql instance.
* `vpc_id` - (Optional, String, ForceNew) ID of VPC.
* `wait_switch` - (Optional, Int) Switch mode when upgrading spec or kernel version: `0` (immediately), `1` (specified time), `2` (maintain window).

The `db_node_set` object supports the following:

* `role` - (Required, String) Node role, such as `Primary` or `Standby`.
* `zone` - (Required, String) Availability zone of the node.
* `dedicated_cluster_id` - (Optional, String) Dedicated cluster ID.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - ID of the resource.
* `create_time` - Creation time.
* `db_instance_status` - Instance status.
* `private_access_ip` - Private access IP.
* `private_access_port` - Private access port.
* `uid` - Instance UID.

## Import

tencentcloudenterprise_postgresql_instance can be imported using the id, e.g.

```
PostgreSQL instance can be imported using the id, e.g.

```
$ terraform import tencentcloudenterprise_postgresql_instance.example postgres-xxxxxxxx
```
```

