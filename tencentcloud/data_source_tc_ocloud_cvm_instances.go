package tencentcloud

import (
	"context"
	"strconv"

	ocloudopcvm "terraform-provider-tencentcloudenterprise/sdk/ocloud/opcvm/v20190625"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceTencentCloudOcloudCvmInstances() *schema.Resource {
	return &schema.Resource{
		Description: "Use this data source to query Ocloud (underlay) CVM instances via OPCVM v2019-06-25.",
		Read:        dataSourceTencentCloudOcloudCvmInstancesRead,

		Schema: map[string]*schema.Schema{
			"instance_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "UUID of the Ocloud CVM instance to query.",
			},
			"instance_name": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Fuzzy name filter for Ocloud CVM instances.",
			},
			"net_version": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Network version filter: `CLASSIC` (underlay) or `VPC`.",
			},
			"zone_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Availability zone ID filter (e.g. `100001`).",
			},
			"host_ip": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Filter instances by host IP.",
			},
			"result_output_file": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Used to save results.",
			},
			"instance_list": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "List of matching Ocloud CVM instances.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"instance_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Instance UUID.",
						},
						"instance_name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Instance display name.",
						},
						"cpu": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "CPU cores.",
						},
						"memory": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Memory size in MB.",
						},
						"status": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Raw status code.",
						},
						"private_ip": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Private IP address.",
						},
						"host_ip": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Host IP address.",
						},
						"zone_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Availability zone ID.",
						},
						"os_name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Operating system name.",
						},
						"arch": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Architecture.",
						},
						"pool": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Resource pool.",
						},
						"instance_type": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Instance type.",
						},
						"create_time": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Creation time.",
						},
					},
				},
			},
		},
	}
}

func dataSourceTencentCloudOcloudCvmInstancesRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("data_source.tencentcloudenterprise_ocloud_cvm_instances.read")()
	if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cvm_instances"); err != nil {
		return err
	}

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := OcloudCvmService{client: meta.(*TencentCloudClient).apiV3Conn}

	var instances []*ocloudopcvm.Instance
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		res, e := service.DescribeInstancesByFilter(
			ctx,
			d.Get("instance_id").(string),
			d.Get("instance_name").(string),
			d.Get("net_version").(string),
			d.Get("zone_id").(string),
			d.Get("host_ip").(string),
		)
		if e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cvm_instances", e))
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
		item := map[string]interface{}{}
		if inst.InstanceId != nil {
			item["instance_id"] = *inst.InstanceId
			ids = append(ids, *inst.InstanceId)
		}
		if inst.InstanceName != nil {
			item["instance_name"] = *inst.InstanceName
		}
		if inst.CPU != nil {
			item["cpu"] = normalizeOcloudCvmCpu(*inst.CPU)
		}
		if inst.Memory != nil {
			item["memory"] = int(*inst.Memory)
		}
		if inst.Status != nil {
			item["status"] = int(*inst.Status)
		}
		if inst.PrivateIpAddress != nil {
			item["private_ip"] = *inst.PrivateIpAddress
		}
		if inst.HostIp != nil {
			item["host_ip"] = *inst.HostIp
		}
		if inst.ZoneId != nil {
			item["zone_id"] = strconv.FormatInt(*inst.ZoneId, 10)
		}
		if inst.OsName != nil {
			item["os_name"] = *inst.OsName
		}
		if inst.Arch != nil {
			item["arch"] = *inst.Arch
		}
		if inst.Pool != nil {
			item["pool"] = *inst.Pool
		}
		if inst.InstanceType != nil {
			item["instance_type"] = *inst.InstanceType
		}
		if inst.CreateTime != nil {
			item["create_time"] = *inst.CreateTime
		}
		list = append(list, item)
	}

	d.SetId(helper.DataResourceIdsHash(ids))
	if err := d.Set("instance_list", list); err != nil {
		return err
	}
	if output, ok := d.GetOk("result_output_file"); ok && output.(string) != "" {
		if err := writeToFile(output.(string), list); err != nil {
			return err
		}
	}
	return nil
}
