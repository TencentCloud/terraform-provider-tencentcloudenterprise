package tencentcloud

import (
	"context"
	"fmt"
	"log"
	"time"

	ocloudcbs "terraform-provider-tencentcloudenterprise/sdk/ocloud/cbs/v20170312"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceTencentCloudOcloudCbsStorage() *schema.Resource {
	return &schema.Resource{
		Description: "Provides a resource to manage an Ocloud (underlay/operations-console) CBS storage disk.",
		Create:      resourceTencentCloudOcloudCbsStorageCreate,
		Read:        resourceTencentCloudOcloudCbsStorageRead,
		Update:      resourceTencentCloudOcloudCbsStorageUpdate,
		Delete:      resourceTencentCloudOcloudCbsStorageDelete,
		Importer: &schema.ResourceImporter{
			State: func(d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
				if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cbs_storage"); err != nil {
					return nil, err
				}
				return schema.ImportStatePassthrough(d, meta)
			},
		},
		CustomizeDiff: func(ctx context.Context, diff *schema.ResourceDiff, meta interface{}) error {
			if diff.Id() != "" && diff.HasChange("storage_size") {
				oldV, newV := diff.GetChange("storage_size")
				if newV.(int) < oldV.(int) {
					return fmt.Errorf("ocloud CBS storage_size cannot be shrunk from %d GB to %d GB", oldV.(int), newV.(int))
				}
			}
			return nil
		},

		Schema: map[string]*schema.Schema{
			"availability_zone": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "The availability zone where the Ocloud CBS disk resides.",
			},
			"storage_type": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validateAllowedStringValue([]string{"CLOUD_BASIC", "CLOUD_PREMIUM", "CLOUD_SSD"}),
				Description:  "Medium type of the Ocloud CBS disk. Valid values: `CLOUD_BASIC`, `CLOUD_PREMIUM`, `CLOUD_SSD`.",
			},
			"storage_size": {
				Type:        schema.TypeInt,
				Required:    true,
				Description: "Volume size of the Ocloud CBS disk in GB. Expanding is supported; shrinking is not supported.",
			},
			"storage_name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Name of the Ocloud CBS disk.",
			},
			"charge_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Default:      "POSTPAID_BY_HOUR",
				ValidateFunc: validateAllowedStringValue([]string{"POSTPAID_BY_HOUR", "PREPAID"}),
				Description:  "Charge type of the Ocloud CBS disk. Default is `POSTPAID_BY_HOUR`.",
			},
			"project_id": {
				Type:        schema.TypeInt,
				Optional:    true,
				ForceNew:    true,
				Default:     0,
				Description: "Project ID of the Ocloud CBS disk. Default is `0`.",
			},
			"internal_direct_create": {
				Type:        schema.TypeBool,
				Optional:    true,
				ForceNew:    true,
				Default:     true,
				Description: "Whether to create the disk directly on the operations plane without tenant billing. Default is `true`.",
			},
			"storage_pool_group": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Description: "Optional CBS storage pool group ID/name to allocate the disk from.",
			},
			"encrypt": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Description: "Optional encryption mode passed to CreateDisks (e.g. `ENCRYPT`).",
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
				Description: "Whether the Ocloud CBS disk is attached to an instance.",
			},
			"disk_uuid": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "UUID of the Ocloud CBS disk.",
			},
			"cbs_disk_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Underlying CBS disk UUID.",
			},
		},
	}
}

func resourceTencentCloudOcloudCbsStorageCreate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cbs_storage.create")()
	if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cbs_storage"); err != nil {
		return err
	}

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := OcloudCbsService{client: meta.(*TencentCloudClient).apiV3Conn}

	zone := d.Get("availability_zone").(string)
	diskType := d.Get("storage_type").(string)
	diskName := d.Get("storage_name").(string)
	chargeType := d.Get("charge_type").(string)
	diskSize := uint64(d.Get("storage_size").(int))
	projectId := uint64(d.Get("project_id").(int))
	internalDirectCreate := d.Get("internal_direct_create").(bool)
	storagePoolGroup := d.Get("storage_pool_group").(string)
	encrypt := d.Get("encrypt").(string)

	var diskId string
	err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
		id, e := service.CreateDisk(ctx, zone, diskType, diskName, chargeType, diskSize, projectId, internalDirectCreate, storagePoolGroup, encrypt)
		if e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_storage", e))
		}
		diskId = id
		return nil
	})
	if err != nil {
		return err
	}

	d.SetId(diskId)

	// Wait until the disk is visible, leaves CREATING state, and metadata (DiskName/DiskType) finishes syncing.
	err = resource.Retry(2*time.Minute, func() *resource.RetryError {
		disk, e := service.DescribeDiskById(ctx, diskId)
		if e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_storage", e))
		}
		if disk == nil {
			time.Sleep(2 * time.Second)
			return resource.RetryableError(fmt.Errorf("ocloud CBS disk %s not visible yet", diskId))
		}
		if disk.DiskState != nil && *disk.DiskState == "CREATING" {
			time.Sleep(2 * time.Second)
			return resource.RetryableError(fmt.Errorf("ocloud CBS disk %s is still CREATING", diskId))
		}
		if disk.DiskName == nil || *disk.DiskName == "" || disk.DiskType == nil || *disk.DiskType == "" {
			time.Sleep(2 * time.Second)
			return resource.RetryableError(fmt.Errorf("ocloud CBS disk %s metadata (DiskName/DiskType) not synced yet", diskId))
		}
		return nil
	})
	if err != nil {
		return err
	}

	return resourceTencentCloudOcloudCbsStorageRead(d, meta)
}

func resourceTencentCloudOcloudCbsStorageRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cbs_storage.read")()
	defer inconsistentCheck(d, meta)()
	if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cbs_storage"); err != nil {
		return err
	}

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := OcloudCbsService{client: meta.(*TencentCloudClient).apiV3Conn}

	diskId := d.Id()
	var disk *ocloudcbs.Disk
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		res, e := service.DescribeDiskById(ctx, diskId)
		if e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_storage", e))
		}
		disk = res
		return nil
	})
	if err != nil {
		// Preserve state on API or guard errors; never clear ID here.
		return err
	}
	if disk == nil {
		d.SetId("")
		return nil
	}

	if disk.Placement != nil {
		if disk.Placement.Zone != nil {
			_ = d.Set("availability_zone", *disk.Placement.Zone)
		}
		if disk.Placement.ProjectId != nil {
			_ = d.Set("project_id", int(*disk.Placement.ProjectId))
		}
	}
	if disk.DiskType != nil {
		_ = d.Set("storage_type", *disk.DiskType)
	}
	if disk.DiskSize != nil {
		_ = d.Set("storage_size", int(*disk.DiskSize))
	}
	if disk.DiskName != nil {
		_ = d.Set("storage_name", *disk.DiskName)
	}
	if disk.DiskChargeType != nil {
		_ = d.Set("charge_type", *disk.DiskChargeType)
	}
	if disk.DiskStoragePoolGroup != nil {
		_ = d.Set("storage_pool_group", *disk.DiskStoragePoolGroup)
	}
	if disk.Encrypt != nil && *disk.Encrypt != "" {
		_ = d.Set("encrypt", *disk.Encrypt)
	}
	if disk.DiskState != nil {
		_ = d.Set("storage_status", *disk.DiskState)
	}
	if disk.LifeState != nil {
		_ = d.Set("life_state", *disk.LifeState)
	}
	if disk.Attached != nil {
		_ = d.Set("attached", *disk.Attached)
	}
	if disk.DiskUuid != nil {
		_ = d.Set("disk_uuid", *disk.DiskUuid)
	}
	if disk.CbsDiskId != nil {
		_ = d.Set("cbs_disk_id", *disk.CbsDiskId)
	}

	return nil
}

func resourceTencentCloudOcloudCbsStorageUpdate(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cbs_storage.update")()
	if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cbs_storage"); err != nil {
		return err
	}

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := OcloudCbsService{client: meta.(*TencentCloudClient).apiV3Conn}

	diskId := d.Id()

	// Resize BEFORE renaming: on yunapi3 CBS, ResizeDisk can overwrite a just-updated DiskName
	// from stale backend metadata if ModifyDiskAttributes runs first in the same apply.
	if d.HasChange("storage_size") {
		oldV, newV := d.GetChange("storage_size")
		if newV.(int) < oldV.(int) {
			return fmt.Errorf("ocloud CBS storage_size cannot be shrunk from %d GB to %d GB", oldV.(int), newV.(int))
		}
		targetSize := uint64(newV.(int))
		err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
			if e := service.ResizeDisk(ctx, diskId, targetSize); e != nil {
				return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_storage", e))
			}
			return nil
		})
		if err != nil {
			return err
		}

		// Wait until DescribeDisks reflects the resized capacity and is no longer EXPANDING.
		err = resource.Retry(2*time.Minute, func() *resource.RetryError {
			disk, e := service.DescribeDiskById(ctx, diskId)
			if e != nil {
				return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_storage", e))
			}
			if disk == nil {
				return resource.NonRetryableError(fmt.Errorf("ocloud CBS disk %s disappeared during resize", diskId))
			}
			state := ""
			if disk.DiskState != nil {
				state = *disk.DiskState
			}
			if disk.DiskSize == nil || *disk.DiskSize != targetSize || state == "EXPANDING" {
				time.Sleep(3 * time.Second)
				return resource.RetryableError(fmt.Errorf("waiting for ocloud CBS disk %s size to become %d GB (current state=%s)", diskId, targetSize, state))
			}
			return nil
		})
		if err != nil {
			return err
		}
	}

	if d.HasChange("storage_name") {
		newName := d.Get("storage_name").(string)
		err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
			if e := service.ModifyDiskName(ctx, diskId, newName); e != nil {
				return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_storage", e))
			}
			return nil
		})
		if err != nil {
			return err
		}

		// DescribeDisks has ~10-15s eventual consistency after ModifyDiskAttributes.
		err = resource.Retry(90*time.Second, func() *resource.RetryError {
			disk, e := service.DescribeDiskById(ctx, diskId)
			if e != nil {
				return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_storage", e))
			}
			if disk == nil {
				return resource.NonRetryableError(fmt.Errorf("ocloud CBS disk %s disappeared during rename", diskId))
			}
			if disk.DiskName == nil || *disk.DiskName != newName {
				time.Sleep(3 * time.Second)
				return resource.RetryableError(fmt.Errorf("waiting for ocloud CBS disk %s name to become %q", diskId, newName))
			}
			return nil
		})
		if err != nil {
			return err
		}
	}

	return resourceTencentCloudOcloudCbsStorageRead(d, meta)
}

func resourceTencentCloudOcloudCbsStorageDelete(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("resource.tencentcloudenterprise_ocloud_cbs_storage.delete")()
	if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cbs_storage"); err != nil {
		return err
	}

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := OcloudCbsService{client: meta.(*TencentCloudClient).apiV3Conn}

	diskId := d.Id()
	err := resource.Retry(writeRetryTimeout, func() *resource.RetryError {
		if e := service.TerminateDisk(ctx, diskId); e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_storage", e))
		}
		return nil
	})
	if err != nil {
		return err
	}

	err = resource.Retry(90*time.Second, func() *resource.RetryError {
		disk, e := service.DescribeDiskById(ctx, diskId)
		if e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_storage", e))
		}
		if disk != nil {
			log.Printf("[DEBUG]%s ocloud CBS disk %s still present (state=%v, life=%v), waiting", logId, diskId, disk.DiskState, disk.LifeState)
			time.Sleep(3 * time.Second)
			return resource.RetryableError(fmt.Errorf("waiting for ocloud CBS disk %s termination", diskId))
		}
		return nil
	})
	return err
}
