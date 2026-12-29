package tencentcloud

import (
	"context"
	"fmt"

	ocloudcbs "terraform-provider-tencentcloudenterprise/sdk/ocloud/cbs/v20170312"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceTencentCloudOcloudCbsStoragePoolGroups() *schema.Resource {
	return &schema.Resource{
		Description: "Use this data source to query Ocloud CBS storage pool groups.",
		Read:        dataSourceTencentCloudOcloudCbsStoragePoolGroupsRead,

		Schema: map[string]*schema.Schema{
			"limit": {
				Type:        schema.TypeInt,
				Optional:    true,
				Description: "Maximum number of storage pool groups to return in a single request.",
			},
			"result_output_file": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Used to save results.",
			},
			"total_count": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "Total number of matching storage pool groups reported by the API.",
			},
			"groups": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "Storage pool groups returned by the Ocloud CBS API.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Storage pool group ID.",
						},
						"name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Storage pool group name.",
						},
						"availability_zone": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Availability zone containing the storage pool group.",
						},
						"disk_type": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Cloud disk media type for the storage pool group.",
						},
						"available": {
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "Whether the API reports available storage capacity.",
						},
						"message": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "API message about storage pool group availability.",
						},
						"binding_type": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Storage pool group binding type.",
						},
					},
				},
			},
		},
	}
}

func dataSourceTencentCloudOcloudCbsStoragePoolGroupsRead(d *schema.ResourceData, meta interface{}) error {
	defer logElapsed("data_source.tencentcloudenterprise_ocloud_cbs_storage_pool_groups.read")()
	defer inconsistentCheck(d, meta)()
	if err := validateOcloudEndpoint(meta, "tencentcloudenterprise_ocloud_cbs_storage_pool_groups"); err != nil {
		return err
	}

	logId := getLogId(contextNil)
	ctx := context.WithValue(context.TODO(), logIdKey, logId)
	service := OcloudCbsService{client: meta.(*TencentCloudClient).apiV3Conn}

	limit := uint64(0)
	if v, ok := d.GetOk("limit"); ok && v.(int) > 0 {
		limit = uint64(v.(int))
	}

	var response *ocloudcbs.DescribeDiskStoragePoolGroupsResponse
	err := resource.Retry(readRetryTimeout, func() *resource.RetryError {
		res, e := service.DescribeDiskStoragePoolGroups(ctx, limit)
		if e != nil {
			return retryError(wrapOcloudApiError(meta, "tencentcloudenterprise_ocloud_cbs_storage_pool_groups", e))
		}
		response = res
		return nil
	})
	if err != nil {
		return err
	}
	if response == nil || response.Response == nil {
		return fmt.Errorf("DescribeDiskStoragePoolGroups returned empty response")
	}

	ids := make([]string, 0, len(response.Response.DiskStoragePoolGroupSet))
	groups := make([]map[string]interface{}, 0, len(response.Response.DiskStoragePoolGroupSet))
	for _, group := range response.Response.DiskStoragePoolGroupSet {
		if group == nil {
			continue
		}
		id := helper.PString(group.DiskStoragePoolGroup)
		ids = append(ids, id)
		groups = append(groups, map[string]interface{}{
			"id":                id,
			"name":              helper.PString(group.DiskStoragePoolGroupName),
			"availability_zone": helper.PString(group.Zone),
			"disk_type":         helper.PString(group.DiskType),
			"available":         group.Available != nil && *group.Available,
			"message":           helper.PString(group.Message),
			"binding_type":      helper.PString(group.PoolBoundType),
		})
	}

	d.SetId(helper.DataResourceIdsHash(ids))
	if err := d.Set("groups", groups); err != nil {
		return err
	}
	if response.Response.TotalCount != nil {
		_ = d.Set("total_count", int(*response.Response.TotalCount))
	}
	if output, ok := d.GetOk("result_output_file"); ok && output.(string) != "" {
		if err := writeToFile(output.(string), groups); err != nil {
			return err
		}
	}
	return nil
}
