package tencentcloud

import (
	"context"

	ocloudcbs "terraform-provider-tencentcloudenterprise/sdk/ocloud/cbs/v20170312"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceTencentCloudOcloudCbsStorages() *schema.Resource {
	return &schema.Resource{
		Description: "Use this data source to query Ocloud (underlay) CBS storages.",
		Read:        dataSourceTencentCloudOcloudCbsStoragesRead,

		Schema: map[string]*schema.Schema{
			"storage_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "ID of the Ocloud CBS disk to query.",
			},
			"storage_name": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Exact name of the Ocloud CBS disk to query.",
			},
			"availability_zone": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Availability zone of the Ocloud CBS disks to query.",
			},
			"result_output_file": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Used to save results.",
			},
			"storage_list": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "List of Ocloud CBS disks matching the query.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"storage_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "ID of the Ocloud CBS disk.",
						},
						"storage_name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Name of the Ocloud CBS disk.",
						},
						"storage_type": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Medium type of the Ocloud CBS disk.",
						},
						"storage_size": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Volume size in GB.",
						},
						"availability_zone": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Availability zone of the Ocloud CBS disk.",
						},
						"charge_type": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Charge type of the Ocloud CBS disk.",
						},
						"storage_status": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Current state of the Ocloud CBS disk.",
						},
						"life_state": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Lifecycle state of the Ocloud CBS disk.",
						},
						"attached": {
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "Whether the disk is attached.",
						},
						"instance_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "ID of the attached instance, if any.",
						},
						"disk_uuid": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "UUID of the Ocloud CBS disk.",
						},
						"storage_pool_group": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Storage pool group of the disk.",
						},
					},
				},
			},
		},
	}
}

func dataSourceTencentCloudOcloudCbsStoragesRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("data_source.tencentcloudenterprise_ocloud_cbs_storages.read")()
	if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cbs_storages"); err != nil {
		return err
	}

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := OcloudCbsService{client: meta.(*TencentCloudClient).apiV3Conn}

	storageId := d.Get("storage_id").(string)
	storageName := d.Get("storage_name").(string)
	zone := d.Get("availability_zone").(string)

	var disks []*ocloudcbs.Disk
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		res, e := service.DescribeDisksByFilter(ctx, storageId, storageName, zone)
		if e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_storages", e))
		}
		disks = res
		return nil
	})
	if err != nil {
		return err
	}

	ids := make([]string, 0, len(disks))
	list := make([]map[string]interface{}, 0, len(disks))
	for _, disk := range disks {
		if disk == nil {
			continue
		}
		item := map[string]interface{}{}
		if disk.DiskId != nil {
			item["storage_id"] = *disk.DiskId
			ids = append(ids, *disk.DiskId)
		}
		if disk.DiskName != nil {
			item["storage_name"] = *disk.DiskName
		}
		if disk.DiskType != nil {
			item["storage_type"] = *disk.DiskType
		}
		if disk.DiskSize != nil {
			item["storage_size"] = int(*disk.DiskSize)
		}
		if disk.Placement != nil && disk.Placement.Zone != nil {
			item["availability_zone"] = *disk.Placement.Zone
		}
		if disk.DiskChargeType != nil {
			item["charge_type"] = *disk.DiskChargeType
		}
		if disk.DiskState != nil {
			item["storage_status"] = *disk.DiskState
		}
		if disk.LifeState != nil {
			item["life_state"] = *disk.LifeState
		}
		if disk.Attached != nil {
			item["attached"] = *disk.Attached
		}
		if disk.InstanceId != nil {
			item["instance_id"] = *disk.InstanceId
		}
		if disk.DiskUuid != nil {
			item["disk_uuid"] = *disk.DiskUuid
		}
		if disk.DiskStoragePoolGroup != nil {
			item["storage_pool_group"] = *disk.DiskStoragePoolGroup
		}
		list = append(list, item)
	}

	d.SetId(helper.DataResourceIdsHash(ids))
	if err := d.Set("storage_list", list); err != nil {
		return err
	}
	if output, ok := d.GetOk("result_output_file"); ok && output.(string) != "" {
		if err := writeToFile(output.(string), list); err != nil {
			return err
		}
	}

	return nil
}
