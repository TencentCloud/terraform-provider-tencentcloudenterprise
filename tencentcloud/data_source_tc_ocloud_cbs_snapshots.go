package tencentcloud

import (
	"context"

	ocloudcbs "terraform-provider-tencentcloudenterprise/sdk/ocloud/cbs/v20170312"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceTencentCloudOcloudCbsSnapshots() *schema.Resource {
	return &schema.Resource{
		Description: "Use this data source to query Ocloud (underlay) CBS snapshots.",
		Read:        dataSourceTencentCloudOcloudCbsSnapshotsRead,

		Schema: map[string]*schema.Schema{
			"snapshot_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "ID of the snapshot to query.",
			},
			"snapshot_name": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Exact name of the snapshot to query.",
			},
			"storage_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "ID of the source CBS disk.",
			},
			"result_output_file": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Used to save results.",
			},
			"snapshot_list": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "List of matching Ocloud CBS snapshots.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"snapshot_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Snapshot ID.",
						},
						"snapshot_name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Snapshot name.",
						},
						"storage_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Source CBS disk ID.",
						},
						"storage_size": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Source disk size in GB.",
						},
						"snapshot_status": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Snapshot state.",
						},
						"percent": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Snapshot creation progress percentage.",
						},
						"create_time": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Snapshot creation time.",
						},
					},
				},
			},
		},
	}
}

func dataSourceTencentCloudOcloudCbsSnapshotsRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("data_source.tencentcloudenterprise_ocloud_cbs_snapshots.read")()
	if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cbs_snapshots"); err != nil {
		return err
	}

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := OcloudCbsService{client: meta.(*TencentCloudClient).apiV3Conn}

	snapshotId := d.Get("snapshot_id").(string)
	snapshotName := d.Get("snapshot_name").(string)
	storageId := d.Get("storage_id").(string)

	var snaps []*ocloudcbs.Snapshot
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		res, e := service.DescribeSnapshotsByFilter(ctx, snapshotId, snapshotName, storageId)
		if e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_snapshots", e))
		}
		snaps = res
		return nil
	})
	if err != nil {
		return err
	}

	ids := make([]string, 0, len(snaps))
	list := make([]map[string]interface{}, 0, len(snaps))
	for _, snap := range snaps {
		if snap == nil {
			continue
		}
		item := map[string]interface{}{}
		if snap.SnapshotId != nil {
			item["snapshot_id"] = *snap.SnapshotId
			ids = append(ids, *snap.SnapshotId)
		}
		if snap.SnapshotName != nil {
			item["snapshot_name"] = *snap.SnapshotName
		}
		if snap.DiskId != nil {
			item["storage_id"] = *snap.DiskId
		}
		if snap.DiskSize != nil {
			item["storage_size"] = int(*snap.DiskSize)
		}
		if snap.SnapshotState != nil {
			item["snapshot_status"] = *snap.SnapshotState
		}
		if snap.Percent != nil {
			item["percent"] = int(*snap.Percent)
		}
		if snap.CreateTime != nil {
			item["create_time"] = *snap.CreateTime
		}
		list = append(list, item)
	}

	d.SetId(helper.DataResourceIdsHash(ids))
	if err := d.Set("snapshot_list", list); err != nil {
		return err
	}
	if output, ok := d.GetOk("result_output_file"); ok && output.(string) != "" {
		if err := writeToFile(output.(string), list); err != nil {
			return err
		}
	}
	return nil
}
