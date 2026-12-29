package tencentcloud

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"

	sdkErrors "terraform-provider-tencentcloudenterprise/sdk/common/errors"
	infrastore "terraform-provider-tencentcloudenterprise/sdk/infrastore/v20200630"
	"terraform-provider-tencentcloudenterprise/tencentcloud/connectivity"
	"terraform-provider-tencentcloudenterprise/tencentcloud/internal/helper"
	"terraform-provider-tencentcloudenterprise/tencentcloud/ratelimit"
)

type InfrastoreService struct {
	client *connectivity.TencentCloudClient
}

// checkInfrastoreStatus verifies the business status wrapped inside infrastore
// responses (`Response.Status`). Success values returned by the TCE operations gateway are
// `200` (OK), `204` (No Content on DELETE), or `0`/omitted when unwrapped.
func checkInfrastoreStatus(status *int64, action string) error {
	if status == nil || *status == 0 || *status == 200 || *status == 204 {
		return nil
	}
	return fmt.Errorf("infrastore api[%s] returned non-success status=%d", action, *status)
}

func isInfrastoreNotFound(err error) bool {
	if err == nil {
		return false
	}
	if sdkErr, ok := err.(*sdkErrors.CloudSDKError); ok {
		code := sdkErr.GetCode()
		msg := strings.ToLower(sdkErr.GetMessage())
		if code == "ResourceNotFound" || strings.HasPrefix(code, "ResourceNotFound.") {
			return true
		}
		if code == "InvalidParameterValue" || code == "InvalidParameter" {
			if strings.Contains(msg, "not exist") || strings.Contains(msg, "not found") || strings.Contains(msg, "no row") {
				return true
			}
		}
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "not exist") || strings.Contains(msg, "not found") || strings.Contains(msg, "no row")
}

// --- RuleGroup ---

func (me *InfrastoreService) CreateOrUpdateRuleGroup(ctx context.Context, cmd *infrastore.CreateOrUpdateRuleGroup) (*infrastore.CreateOrUpdateRuleGroup, error) {
	logId := getLogId(ctx)
	request := infrastore.NewCreateOrUpdateRuleGroupRequest()
	request.Command = cmd

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseInfrastoreClient().CreateOrUpdateRuleGroup(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return nil, err
	}
	if response == nil || response.Response == nil {
		return nil, fmt.Errorf("api[%s] returned empty response", request.GetAction())
	}
	if err := checkInfrastoreStatus(response.Response.Status, request.GetAction()); err != nil {
		return nil, err
	}
	return response.Response.Data, nil
}

func (me *InfrastoreService) DescribeRuleGroupById(ctx context.Context, id string) (*infrastore.CreateOrUpdateRuleGroup, error) {
	logId := getLogId(ctx)
	request := infrastore.NewGetRuleGroupRequest()
	request.Id = helper.String(id)

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseInfrastoreClient().GetRuleGroupWithData(request)
	if err != nil {
		if isInfrastoreNotFound(err) {
			return nil, nil
		}
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return nil, err
	}
	if response == nil || response.Response == nil {
		return nil, nil
	}
	if response.Response.Status != nil && *response.Response.Status == 404 {
		return nil, nil
	}
	if err := checkInfrastoreStatus(response.Response.Status, request.GetAction()); err != nil {
		return nil, err
	}
	return response.Response.Data, nil
}

func (me *InfrastoreService) DescribeRuleGroupsByFilter(ctx context.Context, params *infrastore.SearchRuleGroups) ([]*infrastore.CreateOrUpdateRuleGroup, int64, error) {
	logId := getLogId(ctx)
	request := infrastore.NewSearchRuleGroupsRequest()
	request.Params = params

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseInfrastoreClient().SearchRuleGroups(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return nil, 0, err
	}
	if response == nil || response.Response == nil {
		return nil, 0, nil
	}
	if err := checkInfrastoreStatus(response.Response.Status, request.GetAction()); err != nil {
		return nil, 0, err
	}
	if response.Response.Data == nil {
		return nil, 0, nil
	}
	var total int64
	if response.Response.Data.TotalCount != nil {
		total = *response.Response.Data.TotalCount
	}
	return response.Response.Data.Groups, total, nil
}

func (me *InfrastoreService) UpdateRuleGroupState(ctx context.Context, id int64, class, enable string, version int64) error {
	logId := getLogId(ctx)
	request := infrastore.NewUpdateRuleGroupStateRequest()
	request.Command = &infrastore.UpdateRuleGroupState{
		ID:      helper.Int64(id),
		Class:   helper.String(class),
		Enable:  helper.String(enable),
		Version: helper.Int64(version),
	}

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseInfrastoreClient().UpdateRuleGroupState(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return err
	}
	if response != nil && response.Response != nil {
		return checkInfrastoreStatus(response.Response.Status, request.GetAction())
	}
	return nil
}

func (me *InfrastoreService) DeleteRuleGroupById(ctx context.Context, id string) error {
	logId := getLogId(ctx)
	request := infrastore.NewDeleteRuleGroupsRequest()
	request.Params = &infrastore.BatchDeleteIds{
		Ids: helper.String(id),
	}

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseInfrastoreClient().DeleteRuleGroups(request)
	if err != nil {
		if isInfrastoreNotFound(err) {
			return nil
		}
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return err
	}
	if response != nil && response.Response != nil {
		return checkInfrastoreStatus(response.Response.Status, request.GetAction())
	}
	return nil
}

// --- Silence ---

func (me *InfrastoreService) CreateSilence(ctx context.Context, cmd *infrastore.CreateOrUpdateSilence) (*infrastore.CreateOrUpdateSilence, error) {
	logId := getLogId(ctx)
	request := infrastore.NewCreateSilenceRequest()
	request.Command = cmd

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseInfrastoreClient().CreateSilence(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return nil, err
	}
	if response == nil || response.Response == nil {
		return nil, fmt.Errorf("api[%s] returned empty response", request.GetAction())
	}
	if err := checkInfrastoreStatus(response.Response.Status, request.GetAction()); err != nil {
		return nil, err
	}
	return response.Response.Data, nil
}

func (me *InfrastoreService) DescribeSilenceById(ctx context.Context, id string) (*infrastore.CreateOrUpdateSilence, error) {
	logId := getLogId(ctx)
	request := infrastore.NewGetSilenceRequest()
	request.Id = helper.String(id)

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseInfrastoreClient().GetSilence(request)
	if err != nil {
		if isInfrastoreNotFound(err) {
			return nil, nil
		}
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return nil, err
	}
	if response == nil || response.Response == nil {
		return nil, nil
	}
	if response.Response.Status != nil && *response.Response.Status == 404 {
		return nil, nil
	}
	if err := checkInfrastoreStatus(response.Response.Status, request.GetAction()); err != nil {
		return nil, err
	}
	return response.Response.Data, nil
}

func (me *InfrastoreService) DescribeSilencesByFilter(ctx context.Context, params *infrastore.SearchSilences) ([]*infrastore.CreateOrUpdateSilence, int64, error) {
	logId := getLogId(ctx)
	request := infrastore.NewSearchSilencesRequest()
	request.Params = params

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseInfrastoreClient().SearchSilences(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return nil, 0, err
	}
	if response == nil || response.Response == nil {
		return nil, 0, nil
	}
	if err := checkInfrastoreStatus(response.Response.Status, request.GetAction()); err != nil {
		return nil, 0, err
	}
	if response.Response.Data == nil {
		return nil, 0, nil
	}
	var total int64
	if response.Response.Data.TotalCount != nil {
		total = *response.Response.Data.TotalCount
	}
	return response.Response.Data.Silences, total, nil
}

func (me *InfrastoreService) UpdateSilence(ctx context.Context, id string, cmd *infrastore.CreateOrUpdateSilence) (*infrastore.CreateOrUpdateSilence, error) {
	logId := getLogId(ctx)
	request := infrastore.NewUpdateSilenceRequest()
	request.Id = helper.String(id)
	request.Command = cmd

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseInfrastoreClient().UpdateSilence(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return nil, err
	}
	if response == nil || response.Response == nil {
		return nil, fmt.Errorf("api[%s] returned empty response", request.GetAction())
	}
	if err := checkInfrastoreStatus(response.Response.Status, request.GetAction()); err != nil {
		return nil, err
	}
	return response.Response.Data, nil
}

func (me *InfrastoreService) DeleteSilenceById(ctx context.Context, id string) error {
	logId := getLogId(ctx)
	request := infrastore.NewDeleteSilencesRequest()
	request.Params = &infrastore.BatchDeleteIds{
		Ids: helper.String(id),
	}

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseInfrastoreClient().DeleteSilences(request)
	if err != nil {
		if isInfrastoreNotFound(err) {
			return nil
		}
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return err
	}
	if response != nil && response.Response != nil {
		return checkInfrastoreStatus(response.Response.Status, request.GetAction())
	}
	return nil
}

// --- Route ---

func (me *InfrastoreService) CreateRoute(ctx context.Context, cmd *infrastore.CreateOrUpdateRoute) (*infrastore.CreateOrUpdateRoute, error) {
	logId := getLogId(ctx)
	request := infrastore.NewCreateRouteRequest()
	request.Command = cmd

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseInfrastoreClient().CreateRoute(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return nil, err
	}
	if response == nil || response.Response == nil {
		return nil, fmt.Errorf("api[%s] returned empty response", request.GetAction())
	}
	if err := checkInfrastoreStatus(response.Response.Status, request.GetAction()); err != nil {
		return nil, err
	}
	return response.Response.Data, nil
}

func (me *InfrastoreService) DescribeRouteById(ctx context.Context, id string) (*infrastore.CreateOrUpdateRoute, error) {
	logId := getLogId(ctx)
	request := infrastore.NewGetRouteRequest()
	request.Id = helper.String(id)

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseInfrastoreClient().GetRoute(request)
	if err != nil {
		if isInfrastoreNotFound(err) {
			return nil, nil
		}
		// TCE operations gateway returns HTTP 500 (Type 9000) instead of 404 for deleted route IDs.
		// Fallback to SearchRoutes to confirm existence cleanly before failing.
		if sdkErr, ok := err.(*sdkErrors.CloudSDKError); ok && sdkErr.GetCode() == "InternalError" {
			targetId, parseErr := strconv.ParseInt(id, 10, 64)
			if parseErr == nil {
				routes, _, searchErr := me.DescribeRoutesByFilter(ctx, &infrastore.SearchRoutes{
					Offset: helper.Int64(0),
					Limit:  helper.Int64(1000),
				})
				if searchErr == nil {
					for _, r := range routes {
						if r != nil && r.Id != nil && *r.Id == targetId {
							return r, nil
						}
					}
					return nil, nil
				}
			}
		}
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return nil, err
	}
	if response == nil || response.Response == nil {
		return nil, nil
	}
	if response.Response.Status != nil && *response.Response.Status == 404 {
		return nil, nil
	}
	if err := checkInfrastoreStatus(response.Response.Status, request.GetAction()); err != nil {
		return nil, err
	}
	return response.Response.Data, nil
}

func (me *InfrastoreService) DescribeRoutesByFilter(ctx context.Context, params *infrastore.SearchRoutes) ([]*infrastore.CreateOrUpdateRoute, int64, error) {
	logId := getLogId(ctx)
	request := infrastore.NewSearchRoutesRequest()
	request.Params = params

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseInfrastoreClient().SearchRoutes(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return nil, 0, err
	}
	if response == nil || response.Response == nil {
		return nil, 0, nil
	}
	if err := checkInfrastoreStatus(response.Response.Status, request.GetAction()); err != nil {
		return nil, 0, err
	}
	if response.Response.Data == nil {
		return nil, 0, nil
	}
	var total int64
	if response.Response.Data.TotalCount != nil {
		total = *response.Response.Data.TotalCount
	}
	return response.Response.Data.RouteReceivers, total, nil
}

func (me *InfrastoreService) UpdateRoute(ctx context.Context, id string, cmd *infrastore.CreateOrUpdateRoute) (*infrastore.CreateOrUpdateRoute, error) {
	logId := getLogId(ctx)
	request := infrastore.NewUpdateRouteRequest()
	request.Id = helper.String(id)
	request.Command = cmd

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseInfrastoreClient().UpdateRoute(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return nil, err
	}
	if response == nil || response.Response == nil {
		return nil, fmt.Errorf("api[%s] returned empty response", request.GetAction())
	}
	if err := checkInfrastoreStatus(response.Response.Status, request.GetAction()); err != nil {
		return nil, err
	}
	return response.Response.Data, nil
}

func (me *InfrastoreService) DeleteRouteById(ctx context.Context, id string) error {
	logId := getLogId(ctx)
	request := infrastore.NewDeleteRoutesRequest()
	request.Params = &infrastore.BatchDeleteIds{
		Ids: helper.String(id),
	}

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseInfrastoreClient().DeleteRoutes(request)
	if err != nil {
		if isInfrastoreNotFound(err) {
			return nil
		}
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return err
	}
	if response != nil && response.Response != nil {
		return checkInfrastoreStatus(response.Response.Status, request.GetAction())
	}
	return nil
}

// --- InfraTemplate (current alarm policy template API) ---

func (me *InfrastoreService) CreateOrUpdateInfraTemplate(ctx context.Context, cmd *infrastore.CreateOrUpdateInfraTemplate) (*infrastore.CreateOrUpdateInfraTemplate, error) {
	logId := getLogId(ctx)
	request := infrastore.NewCreateOrUpdateInfraTemplateRequest()
	request.Command = cmd

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseInfrastoreClient().CreateOrUpdateInfraTemplate(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return nil, err
	}
	if response == nil || response.Response == nil {
		return nil, fmt.Errorf("api[%s] returned empty response", request.GetAction())
	}
	if err := checkInfrastoreStatus(response.Response.Status, request.GetAction()); err != nil {
		return nil, err
	}
	return response.Response.Data, nil
}

func (me *InfrastoreService) DescribeInfraTemplateById(ctx context.Context, id string) (*infrastore.CreateOrUpdateInfraTemplate, error) {
	items, _, err := me.DescribeInfraTemplatesByFilter(ctx, &infrastore.ListInfraTemplates{
		Ids:    helper.String(id),
		Offset: helper.Int64(0),
		Limit:  helper.Int64(10),
	})
	if err != nil {
		if isInfrastoreNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	for _, it := range items {
		if it != nil && it.Id != nil && strconv.FormatInt(*it.Id, 10) == id {
			return it, nil
		}
	}
	return nil, nil
}

func (me *InfrastoreService) DescribeInfraTemplatesByFilter(ctx context.Context, params *infrastore.ListInfraTemplates) ([]*infrastore.CreateOrUpdateInfraTemplate, int64, error) {
	logId := getLogId(ctx)
	request := infrastore.NewListInfraTemplatesRequest()
	request.Params = params

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseInfrastoreClient().ListInfraTemplates(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return nil, 0, err
	}
	if response == nil || response.Response == nil {
		return nil, 0, nil
	}
	if err := checkInfrastoreStatus(response.Response.Status, request.GetAction()); err != nil {
		return nil, 0, err
	}
	if response.Response.Data == nil {
		return nil, 0, nil
	}
	var total int64
	if response.Response.Data.TotalCount != nil {
		total = *response.Response.Data.TotalCount
	}
	return response.Response.Data.Templates, total, nil
}

func (me *InfrastoreService) DeleteInfraTemplateById(ctx context.Context, id, templateType string) error {
	logId := getLogId(ctx)
	request := infrastore.NewDeleteInfraTemplatesRequest()
	request.Params = &infrastore.DeleteInfraTemplates{
		Ids:          helper.String(id),
		TemplateType: helper.String(templateType),
	}

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseInfrastoreClient().DeleteInfraTemplates(request)
	if err != nil {
		if isInfrastoreNotFound(err) {
			return nil
		}
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return err
	}
	if response != nil && response.Response != nil {
		return checkInfrastoreStatus(response.Response.Status, request.GetAction())
	}
	return nil
}

// --- NoticeContentTmpl (current notification content template API) ---

func (me *InfrastoreService) CreateNoticeContentTmpl(ctx context.Context, cmd *infrastore.NoticeContentTmpl) (*infrastore.NoticeContentTmpl, error) {
	logId := getLogId(ctx)
	request := infrastore.NewCreateNoticeContentTmplRequest()
	request.Command = cmd

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseInfrastoreClient().CreateNoticeContentTmpl(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return nil, err
	}
	if response == nil || response.Response == nil {
		return nil, fmt.Errorf("api[%s] returned empty response", request.GetAction())
	}
	if err := checkInfrastoreStatus(response.Response.Status, request.GetAction()); err != nil {
		return nil, err
	}
	return response.Response.Data, nil
}

func (me *InfrastoreService) DescribeNoticeContentTmplById(ctx context.Context, id string) (*infrastore.NoticeContentTmpl, error) {
	logId := getLogId(ctx)
	request := infrastore.NewDescribeNoticeContentTmplRequest()
	request.Id = helper.String(id)

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseInfrastoreClient().DescribeNoticeContentTmpl(request)
	if err != nil {
		if isInfrastoreNotFound(err) {
			return nil, nil
		}
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return nil, err
	}
	if response == nil || response.Response == nil {
		return nil, nil
	}
	if response.Response.Status != nil && *response.Response.Status == 404 {
		return nil, nil
	}
	if err := checkInfrastoreStatus(response.Response.Status, request.GetAction()); err != nil {
		return nil, err
	}
	return response.Response.Data, nil
}

func (me *InfrastoreService) DescribeNoticeContentTmplsByFilter(ctx context.Context, cmd *infrastore.DescribeNoticeContentTmplsCommand) ([]*infrastore.NoticeContentTmpl, int64, error) {
	logId := getLogId(ctx)
	request := infrastore.NewDescribeNoticeContentTmplsRequest()
	request.Command = cmd

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseInfrastoreClient().DescribeNoticeContentTmpls(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return nil, 0, err
	}
	if response == nil || response.Response == nil {
		return nil, 0, nil
	}
	if err := checkInfrastoreStatus(response.Response.Status, request.GetAction()); err != nil {
		return nil, 0, err
	}
	if response.Response.Data == nil {
		return nil, 0, nil
	}
	var total int64
	if response.Response.Data.TotalCount != nil {
		total = *response.Response.Data.TotalCount
	}
	return response.Response.Data.NoticeContentTmpls, total, nil
}

func (me *InfrastoreService) ModifyNoticeContentTmpl(ctx context.Context, id string, cmd *infrastore.NoticeContentTmpl) (*infrastore.NoticeContentTmpl, error) {
	logId := getLogId(ctx)
	request := infrastore.NewModifyNoticeContentTmplRequest()
	request.Id = helper.String(id)
	request.Command = cmd

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseInfrastoreClient().ModifyNoticeContentTmpl(request)
	if err != nil {
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return nil, err
	}
	if response == nil || response.Response == nil {
		return nil, fmt.Errorf("api[%s] returned empty response", request.GetAction())
	}
	if err := checkInfrastoreStatus(response.Response.Status, request.GetAction()); err != nil {
		return nil, err
	}
	return response.Response.Data, nil
}

func (me *InfrastoreService) DeleteNoticeContentTmplById(ctx context.Context, id string) error {
	logId := getLogId(ctx)
	request := infrastore.NewDeleteNoticeContentTmplsRequest()
	request.Params = &infrastore.BatchDeleteIds{
		Ids: helper.String(id),
	}

	ratelimit.Check(request.GetAction())
	response, err := me.client.UseInfrastoreClient().DeleteNoticeContentTmpls(request)
	if err != nil {
		if isInfrastoreNotFound(err) {
			return nil
		}
		log.Printf("[CRITAL]%s api[%s] fail, request body [%s], reason[%s]\n",
			logId, request.GetAction(), request.ToJsonString(), err.Error())
		return err
	}
	if response != nil && response.Response != nil {
		return checkInfrastoreStatus(response.Response.Status, request.GetAction())
	}
	return nil
}
