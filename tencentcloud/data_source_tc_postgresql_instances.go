/*
Use this data source to query detailed information of postgresql instances.

# Example Usage

```hcl

	data "tencentcloudenterprise_postgresql_instances" "example" {
	  name = "tf-pg-example"
	}

```
*/
package tencentcloud

import (
	"context"
	"strconv"

	postgresql "terraform-provider-tencentcloudenterprise/sdk/postgres/v20170312"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func init() {
	registerDataDescriptionProvider("tencentcloudenterprise_postgresql_instances", CNDescription{
		TerraformTypeCN: "PostgreSQL 实例列表",
		DescriptionCN:   "提供 PostgreSQL 实例列表数据源，用于查询 PostgreSQL 实例的基本信息、规格、网络和节点配置。",
		AttributesCN: map[string]string{
			"id":                  "PostgreSQL 实例 ID",
			"name":                "PostgreSQL 实例名称",
			"project_id":          "项目 ID",
			"instance_list":       "实例列表",
			"charge_type":         "计费类型",
			"auto_renew_flag":     "自动续费标识",
			"vpc_id":              "VPC ID",
			"subnet_id":           "子网 ID",
			"availability_zone":   "可用区",
			"platform_project_id": "TCE 项目 ID",
			"engine_version":      "社区版本",
			"db_major_version":    "数据库大版本",
			"db_kernel_version":   "内核版本",
			"db_engine":           "数据库引擎",
			"charset":             "字符集",
			"memory":              "内存大小（GB）",
			"cpu":                 "CPU 核数",
			"storage":             "磁盘容量（GB）",
			"storage_type":        "存储类型",
			"category":            "实例系列",
			"deletion_protection": "是否开启删除保护",
			"create_time":         "创建时间",
			"private_access_ip":   "内网访问 IP",
			"private_access_port": "内网访问端口",
			"status":              "实例状态",
			"db_node_set":         "实例节点分布信息",
			"tags":                "实例标签",
			"result_output_file":  "用于保存查询结果",
		},
	})
}

func dataSourceTencentCloudPostgresqlInstances() *schema.Resource {
	return &schema.Resource{
		Read:        dataSourceTencentCloudPostgresqlInstancesRead,
		Description: "Use this data source to query detailed information of postgresql instances.",
		Schema: map[string]*schema.Schema{
			"id": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "ID of the postgresql instance to query.",
			},
			"name": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Name of the postgresql instance to query.",
			},
			"project_id": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Project ID of the postgresql instance to query.",
			},
			"instance_list": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "A list of postgresql instances.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "ID of the postgresql instance.",
						},
						"name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Name of the postgresql instance.",
						},
						"charge_type": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Charge type of the postgresql instance.",
						},
						"auto_renew_flag": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Auto renew flag.",
						},
						"vpc_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "ID of VPC.",
						},
						"subnet_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "ID of subnet.",
						},
						"availability_zone": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Availability zone.",
						},
						"project_id": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Project ID.",
						},
						"platform_project_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "TCE platform project ID.",
						},
						"engine_version": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Version of the postgresql database engine.",
						},
						"db_major_version": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "PostgreSQL major version.",
						},
						"db_kernel_version": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "PostgreSQL kernel version.",
						},
						"db_engine": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Database engine.",
						},
						"charset": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Charset of the postgresql instance.",
						},
						"memory": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Memory size in GB.",
						},
						"cpu": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "CPU cores.",
						},
						"storage": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Storage size in GB.",
						},
						"storage_type": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Storage type.",
						},
						"category": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Instance category.",
						},
						"deletion_protection": {
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "Whether deletion protection is enabled.",
						},
						"create_time": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Creation time.",
						},
						"private_access_ip": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "IP address for private access.",
						},
						"private_access_port": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Port for private access.",
						},
						"status": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Instance status.",
						},
						"db_node_set": {
							Type:        schema.TypeList,
							Computed:    true,
							Description: "Instance node deployment information.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"role": {
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Node role.",
									},
									"zone": {
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Node zone.",
									},
									"dedicated_cluster_id": {
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Dedicated cluster ID.",
									},
								},
							},
						},
						"tags": {
							Type:        schema.TypeMap,
							Computed:    true,
							Description: "Instance tags.",
						},
					},
				},
			},
			"result_output_file": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Used to save results.",
			},
		},
	}
}

func dataSourceTencentCloudPostgresqlInstancesRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("data_source.tencentcloudenterprise_postgresql_instances.read")()
	defer inconsistentCheck(d, meta)()

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := PostgresqlService{client: meta.(*TencentCloudClient).apiV3Conn}

	var filters []*postgresql.Filter
	if v, ok := d.GetOk("id"); ok {
		filters = append(filters, &postgresql.Filter{
			Name:   helper.String("db-instance-id"),
			Values: []*string{helper.String(v.(string))},
		})
	}
	if v, ok := d.GetOk("name"); ok {
		filters = append(filters, &postgresql.Filter{
			Name:   helper.String("db-instance-name"),
			Values: []*string{helper.String(v.(string))},
		})
	}
	if v, ok := d.GetOkExists("project_id"); ok {
		filters = append(filters, &postgresql.Filter{
			Name:   helper.String("db-project-id"),
			Values: []*string{helper.String(strconv.Itoa(v.(int)))},
		})
	}

	var instances []*postgresql.DBInstance
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		res, e := service.DescribePostgresqlInstances(ctx, filters)
		if e != nil {
			return retryError(e)
		}
		instances = res
		return nil
	})
	if err != nil {
		return err
	}

	ids := make([]string, 0, len(instances))
	list := make([]map[string]interface{}, 0, len(instances))
	for _, inst := range instances {
		if inst == nil {
			continue
		}
		m := map[string]interface{}{}
		if inst.DBInstanceId != nil {
			m["id"] = *inst.DBInstanceId
			ids = append(ids, *inst.DBInstanceId)
		}
		if inst.DBInstanceName != nil {
			m["name"] = *inst.DBInstanceName
		}
		if inst.PayType != nil {
			chargeType := COMMON_PAYTYPE_POSTPAID
			if *inst.PayType == POSTGRESQL_PAYTYPE_PREPAID || *inst.PayType == COMMON_PAYTYPE_PREPAID {
				chargeType = COMMON_PAYTYPE_PREPAID
			}
			m["charge_type"] = chargeType
		}
		if inst.AutoRenew != nil {
			m["auto_renew_flag"] = int(*inst.AutoRenew)
		}
		if inst.VpcId != nil {
			m["vpc_id"] = *inst.VpcId
		}
		if inst.SubnetId != nil {
			m["subnet_id"] = *inst.SubnetId
		}
		if inst.Zone != nil {
			m["availability_zone"] = *inst.Zone
		}
		if inst.ProjectId != nil {
			m["project_id"] = int(*inst.ProjectId)
		}
		if inst.PlatformProjectId != nil {
			m["platform_project_id"] = *inst.PlatformProjectId
		}
		if inst.DBVersion != nil {
			m["engine_version"] = *inst.DBVersion
		}
		if inst.DBMajorVersion != nil {
			m["db_major_version"] = *inst.DBMajorVersion
		}
		if inst.DBKernelVersion != nil {
			m["db_kernel_version"] = *inst.DBKernelVersion
		}
		if inst.DBEngine != nil {
			m["db_engine"] = *inst.DBEngine
		}
		if inst.DBCharset != nil {
			m["charset"] = *inst.DBCharset
		}
		if inst.DBInstanceMemory != nil {
			m["memory"] = int(*inst.DBInstanceMemory)
		}
		if inst.DBInstanceCpu != nil {
			m["cpu"] = int(*inst.DBInstanceCpu)
		}
		if inst.DBInstanceStorage != nil {
			m["storage"] = int(*inst.DBInstanceStorage)
		}
		if inst.DBInstanceStorageType != nil {
			m["storage_type"] = *inst.DBInstanceStorageType
		}
		if inst.Category != nil {
			m["category"] = *inst.Category
		}
		if inst.DeletionProtection != nil {
			m["deletion_protection"] = *inst.DeletionProtection
		}
		if inst.CreateTime != nil {
			m["create_time"] = *inst.CreateTime
		}
		if inst.DBInstanceStatus != nil {
			m["status"] = *inst.DBInstanceStatus
		}

		for _, net := range inst.DBInstanceNetInfo {
			if net == nil || net.NetType == nil {
				continue
			}
			if *net.NetType == "private" || *net.NetType == "inner" {
				if net.Ip != nil {
					m["private_access_ip"] = *net.Ip
				}
				if net.Port != nil {
					m["private_access_port"] = int(*net.Port)
				}
				break
			}
		}

		nodes := make([]map[string]interface{}, 0, len(inst.DBNodeSet))
		for _, node := range inst.DBNodeSet {
			if node == nil {
				continue
			}
			nm := map[string]interface{}{}
			if node.Role != nil {
				nm["role"] = *node.Role
			}
			if node.Zone != nil {
				nm["zone"] = *node.Zone
			}
			if node.DedicatedClusterId != nil {
				nm["dedicated_cluster_id"] = *node.DedicatedClusterId
			}
			nodes = append(nodes, nm)
		}
		m["db_node_set"] = nodes

		tags := make(map[string]string, len(inst.TagList))
		for _, t := range inst.TagList {
			if t != nil && t.TagKey != nil && t.TagValue != nil {
				tags[*t.TagKey] = *t.TagValue
			}
		}
		m["tags"] = tags

		list = append(list, m)
	}

	d.SetId(helper.DataResourceIdsHash(ids))
	_ = d.Set("instance_list", list)

	if output, ok := d.GetOk("result_output_file"); ok && output.(string) != "" {
		if err := writeToFile(output.(string), list); err != nil {
			return err
		}
	}
	return nil
}
