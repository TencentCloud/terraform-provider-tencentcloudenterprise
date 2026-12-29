package tencentcloud

import (
	"context"
	"strconv"

	ocloudopcvm "terraform-provider-tencentcloudenterprise/sdk/ocloud/opcvm/v20190625"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceTencentCloudOcloudCvmHosts() *schema.Resource {
	return &schema.Resource{
		Description: "Use this data source to query Ocloud (underlay) host servers via OPCVM v2019-06-25.",
		Read:        dataSourceTencentCloudOcloudCvmHostsRead,

		Schema: map[string]*schema.Schema{
			"zone_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Availability zone ID filter.",
			},
			"net_version": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Network version filter (`CLASSIC` or `VPC`).",
			},
			"host_ip": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Host IP filter.",
			},
			"sold_pool": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Sold pool name filter.",
			},
			"result_output_file": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Used to save results.",
			},
			"host_list": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "List of matching underlay host servers.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"host_uuid": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Host UUID.",
						},
						"host_ip": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Host IP.",
						},
						"host_asset": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Host asset ID.",
						},
						"host_type": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Host machine type.",
						},
						"zone_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Availability zone ID.",
						},
						"pool": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Resource pool name.",
						},
						"sold_pool": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Sold pool name.",
						},
						"network_type": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Network type (`CLASSIC` or `VPC`).",
						},
						"host_state": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Host state (e.g. `ONLINE`).",
						},
						"host_status": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Host health status (e.g. `NORMAL`).",
						},
						"arch": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "CPU architecture.",
						},
						"cpu_total": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Total CPU cores.",
						},
						"cpu_available": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Available CPU cores.",
						},
						"memory_total": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Total memory in MB.",
						},
						"memory_available": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Available memory in MB.",
						},
					},
				},
			},
		},
	}
}

func dataSourceTencentCloudOcloudCvmHostsRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("data_source.tencentcloudenterprise_ocloud_cvm_hosts.read")()
	if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cvm_hosts"); err != nil {
		return err
	}

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := OcloudCvmService{client: meta.(*TencentCloudClient).apiV3Conn}

	var hosts []*ocloudopcvm.HostItem
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		res, e := service.DescribeHostsByFilter(
			ctx,
			d.Get("zone_id").(string),
			d.Get("net_version").(string),
			d.Get("host_ip").(string),
			d.Get("sold_pool").(string),
		)
		if e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cvm_hosts", e))
		}
		hosts = res
		return nil
	})
	if err != nil {
		return err
	}

	ids := make([]string, 0, len(hosts))
	list := make([]map[string]interface{}, 0, len(hosts))
	for _, h := range hosts {
		if h == nil {
			continue
		}
		item := map[string]interface{}{}
		if h.HostUuid != nil {
			item["host_uuid"] = *h.HostUuid
			ids = append(ids, *h.HostUuid)
		}
		if h.HostIp != nil {
			item["host_ip"] = *h.HostIp
		}
		if h.HostAsset != nil {
			item["host_asset"] = *h.HostAsset
		}
		if h.HostType != nil {
			item["host_type"] = *h.HostType
		}
		if h.ZoneId != nil {
			item["zone_id"] = strconv.FormatInt(*h.ZoneId, 10)
		}
		if h.Pool != nil {
			item["pool"] = *h.Pool
		}
		if h.SoldPoolName != nil {
			item["sold_pool"] = *h.SoldPoolName
		}
		if h.NetworkType != nil {
			item["network_type"] = *h.NetworkType
		}
		if h.HostState != nil {
			item["host_state"] = *h.HostState
		}
		if h.HostStatus != nil {
			item["host_status"] = *h.HostStatus
		}
		if h.Arch != nil {
			item["arch"] = *h.Arch
		}
		if h.HostResource != nil {
			if h.HostResource.CpuTotal != nil {
				item["cpu_total"] = normalizeOcloudCvmCpu(*h.HostResource.CpuTotal)
			}
			if h.HostResource.CpuAvailable != nil {
				item["cpu_available"] = normalizeOcloudCvmCpu(*h.HostResource.CpuAvailable)
			}
			if h.HostResource.MemoryTotal != nil {
				item["memory_total"] = int(*h.HostResource.MemoryTotal)
			}
			if h.HostResource.MemoryAvailable != nil {
				item["memory_available"] = int(*h.HostResource.MemoryAvailable)
			}
		}
		list = append(list, item)
	}

	d.SetId(helper.DataResourceIdsHash(ids))
	if err := d.Set("host_list", list); err != nil {
		return err
	}
	if output, ok := d.GetOk("result_output_file"); ok && output.(string) != "" {
		if err := writeToFile(output.(string), list); err != nil {
			return err
		}
	}
	return nil
}
