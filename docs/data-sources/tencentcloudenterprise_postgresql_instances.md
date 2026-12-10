---
subcategory: "TencentDB for PostgreSQL(PostgreSQL)"
layout: "tencentcloudenterprise"
page_title: "TencentCloudEnterprise: tencentcloudenterprise_postgresql_instances"
sidebar_current: "docs-tencentcloudenterprise-datasource-postgresql_instances"
description: |-
  Use this data source to query detailed information of postgresql instances.
---

# tencentcloudenterprise_postgresql_instances

Use this data source to query detailed information of postgresql instances.

## Example Usage

```hcl
data "tencentcloudenterprise_postgresql_instances" "example" {
  name = "tf-pg-example"
}
```

## Argument Reference

The following arguments are supported:

* `id` - (Optional, String) ID of the postgresql instance to query.
* `name` - (Optional, String) Name of the postgresql instance to query.
* `project_id` - (Optional, Int) Project ID of the postgresql instance to query.
* `result_output_file` - (Optional, String) Used to save results.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `instance_list` - A list of postgresql instances.
  * `auto_renew_flag` - Auto renew flag.
  * `availability_zone` - Availability zone.
  * `category` - Instance category.
  * `charge_type` - Charge type of the postgresql instance.
  * `charset` - Charset of the postgresql instance.
  * `cpu` - CPU cores.
  * `create_time` - Creation time.
  * `db_engine` - Database engine.
  * `db_kernel_version` - PostgreSQL kernel version.
  * `db_major_version` - PostgreSQL major version.
  * `db_node_set` - Instance node deployment information.
    * `dedicated_cluster_id` - Dedicated cluster ID.
    * `role` - Node role.
    * `zone` - Node zone.
  * `deletion_protection` - Whether deletion protection is enabled.
  * `engine_version` - Version of the postgresql database engine.
  * `id` - ID of the postgresql instance.
  * `memory` - Memory size in GB.
  * `name` - Name of the postgresql instance.
  * `platform_project_id` - TCE platform project ID.
  * `private_access_ip` - IP address for private access.
  * `private_access_port` - Port for private access.
  * `project_id` - Project ID.
  * `status` - Instance status.
  * `storage_type` - Storage type.
  * `storage` - Storage size in GB.
  * `subnet_id` - ID of subnet.
  * `tags` - Instance tags.
  * `vpc_id` - ID of VPC.

