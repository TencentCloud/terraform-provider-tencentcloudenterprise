package tencentcloud

import (
	"context"
	"fmt"
	"strings"
	"time"

	ocloudcbs "terraform-provider-tencentcloudenterprise/sdk/ocloud/cbs/v20170312"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceTencentCloudOcloudCbsSnapshot() *schema.Resource {
	return &schema.Resource{
		Description: "Provides a resource to manage an Ocloud (underlay) CBS snapshot.",
		Create:      resourceTencentCloudOcloudCbsSnapshotCreate,
		Read:        resourceTencentCloudOcloudCbsSnapshotRead,
		Delete:      resourceTencentCloudOcloudCbsSnapshotDelete,
		Importer: &schema.ResourceImporter{
			State: func(d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
				if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cbs_snapshot"); err != nil {
					return nil, err
				}
				return schema.ImportStatePassthrough(d, meta)
			},
		},

		Schema: map[string]*schema.Schema{
			"storage_id": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "ID of the Ocloud CBS disk to snapshot.",
			},
			"snapshot_name": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Name of the snapshot. Cannot be updated in place on the Ocloud CBS API.",
			},
			"internal_direct_create": {
				Type:        schema.TypeBool,
				Optional:    true,
				ForceNew:    true,
				Default:     true,
				Description: "Whether to create the snapshot directly on the operations plane. Default is `true`.",
			},
			"project_id": {
				Type:        schema.TypeInt,
				Optional:    true,
				ForceNew:    true,
				Description: "Optional project ID for the snapshot.",
			},
			"snapshot_status": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Current state of the snapshot (e.g. `NORMAL`, `CREATING`).",
			},
			"storage_size": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "Size of the source disk in GB.",
			},
			"percent": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "Snapshot creation progress percentage.",
			},
			"create_time": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Creation time of the snapshot.",
			},
		},
	}
}

func resourceTencentCloudOcloudCbsSnapshotCreate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cbs_snapshot.create")()
	if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cbs_snapshot"); err != nil {
		return err
	}

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := OcloudCbsService{client: meta.(*TencentCloudClient).apiV3Conn}

	storageId := d.Get("storage_id").(string)
	snapshotName := d.Get("snapshot_name").(string)
	internalDirectCreate := d.Get("internal_direct_create").(bool)
	var projectId *int64
	if v, ok := d.GetOkExists("project_id"); ok {
		pid := int64(v.(int))
		projectId = &pid
	}

	var snapshotId string
	err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
		id, e := service.CreateSnapshot(ctx, storageId, snapshotName, projectId, internalDirectCreate)
		if e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_snapshot", e))
		}
		snapshotId = id
		return nil
	})
	if err != nil {
		return err
	}

	d.SetId(snapshotId)

	err = resource.Retry(5*time.Minute, func() *resource.RetryError {
		snap, e := service.DescribeSnapshotById(ctx, snapshotId)
		if e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_snapshot", e))
		}
		if snap == nil {
			time.Sleep(3 * time.Second)
			return resource.RetryableError(fmt.Errorf("ocloud CBS snapshot %s not visible yet", snapshotId))
		}
		state := ""
		if snap.SnapshotState != nil {
			state = strings.ToUpper(strings.TrimSpace(*snap.SnapshotState))
		}
		if state == "NORMAL" {
			return nil
		}
		if state == "CREATE_FAILED" || state == "FAILED" {
			return resource.NonRetryableError(fmt.Errorf("ocloud CBS snapshot %s entered failed state %q", snapshotId, state))
		}
		time.Sleep(3 * time.Second)
		return resource.RetryableError(fmt.Errorf("waiting for ocloud CBS snapshot %s to become NORMAL (current state=%s)", snapshotId, state))
	})
	if err != nil {
		return err
	}

	return resourceTencentCloudOcloudCbsSnapshotRead(d, meta)
}

func resourceTencentCloudOcloudCbsSnapshotRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cbs_snapshot.read")()
	defer inconsistentCheck(d, meta)()
	if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cbs_snapshot"); err != nil {
		return err
	}

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := OcloudCbsService{client: meta.(*TencentCloudClient).apiV3Conn}

	snapshotId := d.Id()
	var snap *ocloudcbs.Snapshot
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		res, e := service.DescribeSnapshotById(ctx, snapshotId)
		if e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_snapshot", e))
		}
		snap = res
		return nil
	})
	if err != nil {
		return err
	}
	if snap == nil {
		d.SetId("")
		return nil
	}

	if snap.DiskId != nil {
		_ = d.Set("storage_id", *snap.DiskId)
	}
	if snap.SnapshotName != nil {
		_ = d.Set("snapshot_name", *snap.SnapshotName)
	}
	if snap.SnapshotState != nil {
		_ = d.Set("snapshot_status", *snap.SnapshotState)
	}
	if snap.DiskSize != nil {
		_ = d.Set("storage_size", int(*snap.DiskSize))
	}
	if snap.Percent != nil {
		_ = d.Set("percent", int(*snap.Percent))
	}
	if snap.CreateTime != nil {
		_ = d.Set("create_time", *snap.CreateTime)
	}
	if snap.Placement != nil && snap.Placement.ProjectId != nil {
		_ = d.Set("project_id", int(*snap.Placement.ProjectId))
	}
	return nil
}

func resourceTencentCloudOcloudCbsSnapshotDelete(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cbs_snapshot.delete")()
	if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cbs_snapshot"); err != nil {
		return err
	}

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := OcloudCbsService{client: meta.(*TencentCloudClient).apiV3Conn}

	snapshotId := d.Id()
	err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
		if e := service.DeleteSnapshot(ctx, snapshotId); e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_snapshot", e))
		}
		return nil
	})
	if err != nil {
		return err
	}

	err = resource.Retry(2*time.Minute, func() *resource.RetryError {
		snap, e := service.DescribeSnapshotById(ctx, snapshotId)
		if e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_snapshot", e))
		}
		if snap != nil {
			time.Sleep(3 * time.Second)
			return resource.RetryableError(fmt.Errorf("waiting for ocloud CBS snapshot %s deletion", snapshotId))
		}
		return nil
	})
	return err
}
