package v20200630

import (
	"encoding/json"

	tchttp "terraform-provider-tencentcloudenterprise/sdk/common/http"
)

// Companion typed response wrappers for actions whose OutputInfo metadata is
// empty in the exported YunAPI preset JSON (`infrastore.json`). Keeping these
// definitions here allows `models.go` and `client.go` to remain cleanly regenerable.

type SearchRuleGroupTemplesData struct {
	Groups     []*CreateOrUpdateRuleGroupTemple `json:"Groups,omitempty" name:"Groups"`
	TotalCount *int64                           `json:"TotalCount,omitempty" name:"TotalCount"`
}

type GetRuleGroupDataResponse struct {
	*tchttp.BaseResponse

	Response *struct {
		Status    *int64                   `json:"Status,omitempty" name:"Status"`
		Data      *CreateOrUpdateRuleGroup `json:"Data,omitempty" name:"Data"`
		RequestId *string                  `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *GetRuleGroupDataResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetRuleGroupDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

func (c *Client) GetRuleGroupWithData(request *GetRuleGroupRequest) (response *GetRuleGroupDataResponse, err error) {
	if request == nil {
		request = NewGetRuleGroupRequest()
	}
	response = &GetRuleGroupDataResponse{
		BaseResponse: &tchttp.BaseResponse{},
	}
	err = c.Send(request, response)
	return
}

type GetRuleGroupTempleDataResponse struct {
	*tchttp.BaseResponse

	Response *struct {
		Status    *int64                         `json:"Status,omitempty" name:"Status"`
		Data      *CreateOrUpdateRuleGroupTemple `json:"Data,omitempty" name:"Data"`
		RequestId *string                        `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *GetRuleGroupTempleDataResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetRuleGroupTempleDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

func (c *Client) GetRuleGroupTempleWithData(request *GetRuleGroupTempleRequest) (response *GetRuleGroupTempleDataResponse, err error) {
	if request == nil {
		request = NewGetRuleGroupTempleRequest()
	}
	response = &GetRuleGroupTempleDataResponse{
		BaseResponse: &tchttp.BaseResponse{},
	}
	err = c.Send(request, response)
	return
}

type CreateOrUpdateRuleGroupTempleDataResponse struct {
	*tchttp.BaseResponse

	Response *struct {
		Status    *int64                         `json:"Status,omitempty" name:"Status"`
		Data      *CreateOrUpdateRuleGroupTemple `json:"Data,omitempty" name:"Data"`
		RequestId *string                        `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *CreateOrUpdateRuleGroupTempleDataResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateOrUpdateRuleGroupTempleDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

func (c *Client) CreateOrUpdateRuleGroupTempleWithData(request *CreateOrUpdateRuleGroupTempleRequest) (response *CreateOrUpdateRuleGroupTempleDataResponse, err error) {
	if request == nil {
		request = NewCreateOrUpdateRuleGroupTempleRequest()
	}
	response = &CreateOrUpdateRuleGroupTempleDataResponse{
		BaseResponse: &tchttp.BaseResponse{},
	}
	err = c.Send(request, response)
	return
}

type SearchRuleGroupTemplesDataResponse struct {
	*tchttp.BaseResponse

	Response *struct {
		Status    *int64                      `json:"Status,omitempty" name:"Status"`
		Data      *SearchRuleGroupTemplesData `json:"Data,omitempty" name:"Data"`
		RequestId *string                     `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *SearchRuleGroupTemplesDataResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *SearchRuleGroupTemplesDataResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

func (c *Client) SearchRuleGroupTemplesWithData(request *SearchRuleGroupTemplesRequest) (response *SearchRuleGroupTemplesDataResponse, err error) {
	if request == nil {
		request = NewSearchRuleGroupTemplesRequest()
	}
	response = &SearchRuleGroupTemplesDataResponse{
		BaseResponse: &tchttp.BaseResponse{},
	}
	err = c.Send(request, response)
	return
}

// --- NoticeContentTmpl (v3.10.12.1+ notification content templates) ---

type NoticeContentHeader struct {
	Name  *string `json:"Name,omitempty" name:"Name"`
	Value *string `json:"Value,omitempty" name:"Value"`
}

type NoticeContentItem struct {
	MatchingStatus *string                `json:"MatchingStatus,omitempty" name:"MatchingStatus"`
	Title          *string                `json:"Title,omitempty" name:"Title"`
	Content        *string                `json:"Content,omitempty" name:"Content"`
	ReqHeaders     []*NoticeContentHeader `json:"ReqHeaders,omitempty" name:"ReqHeaders"`
	ReqBody        *string                `json:"ReqBody,omitempty" name:"ReqBody"`
}

type NoticeContentEntry struct {
	MatchingChannel  *string              `json:"MatchingChannel,omitempty" name:"MatchingChannel"`
	ContentTemplates []*NoticeContentItem `json:"ContentTemplates,omitempty" name:"ContentTemplates"`
}

type NoticeContentTmpl struct {
	Id             *string               `json:"Id,omitempty" name:"Id"`
	Name           *string               `json:"Name,omitempty" name:"Name"`
	MatchingSource *string               `json:"MatchingSource,omitempty" name:"MatchingSource"`
	TemplateSource *int64                `json:"TemplateSource,omitempty" name:"TemplateSource"`
	NoticeContents []*NoticeContentEntry `json:"NoticeContents,omitempty" name:"NoticeContents"`
	CreatedAt      *string               `json:"CreatedAt,omitempty" name:"CreatedAt"`
	UpdatedAt      *string               `json:"UpdatedAt,omitempty" name:"UpdatedAt"`
	UpdatedBy      *string               `json:"UpdatedBy,omitempty" name:"UpdatedBy"`
}

type DescribeNoticeContentTmplsCommand struct {
	Id              *string  `json:"Id,omitempty" name:"Id"`
	Name            *string  `json:"Name,omitempty" name:"Name"`
	Offset          *int64   `json:"Offset,omitempty" name:"Offset"`
	Limit           *int64   `json:"Limit,omitempty" name:"Limit"`
	TemplateSources []*int64 `json:"TemplateSources,omitempty" name:"TemplateSources"`
}

type DescribeNoticeContentTmplsData struct {
	TotalCount         *int64               `json:"TotalCount,omitempty" name:"TotalCount"`
	NoticeContentTmpls []*NoticeContentTmpl `json:"NoticeContentTmpls,omitempty" name:"NoticeContentTmpls"`
}

type CreateNoticeContentTmplRequest struct {
	*tchttp.BaseRequest
	Command *NoticeContentTmpl `json:"Command,omitempty" name:"Command"`
}

func NewCreateNoticeContentTmplRequest() *CreateNoticeContentTmplRequest {
	r := &CreateNoticeContentTmplRequest{BaseRequest: &tchttp.BaseRequest{}}
	r.Init().WithApiInfo("infrastore", APIVersion, "CreateNoticeContentTmpl")
	return r
}

func (r *CreateNoticeContentTmplRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateNoticeContentTmplRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateNoticeContentTmplResponse struct {
	*tchttp.BaseResponse
	Response *struct {
		Status    *int64             `json:"Status,omitempty" name:"Status"`
		Data      *NoticeContentTmpl `json:"Data,omitempty" name:"Data"`
		RequestId *string            `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *CreateNoticeContentTmplResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateNoticeContentTmplResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

func (c *Client) CreateNoticeContentTmpl(request *CreateNoticeContentTmplRequest) (*CreateNoticeContentTmplResponse, error) {
	if request == nil {
		request = NewCreateNoticeContentTmplRequest()
	}
	resp := &CreateNoticeContentTmplResponse{BaseResponse: &tchttp.BaseResponse{}}
	err := c.Send(request, resp)
	return resp, err
}

type DescribeNoticeContentTmplRequest struct {
	*tchttp.BaseRequest
	Id *string `json:"Id,omitempty" name:"Id"`
}

func NewDescribeNoticeContentTmplRequest() *DescribeNoticeContentTmplRequest {
	r := &DescribeNoticeContentTmplRequest{BaseRequest: &tchttp.BaseRequest{}}
	r.Init().WithApiInfo("infrastore", APIVersion, "DescribeNoticeContentTmpl")
	return r
}

func (r *DescribeNoticeContentTmplRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeNoticeContentTmplRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeNoticeContentTmplResponse struct {
	*tchttp.BaseResponse
	Response *struct {
		Status    *int64             `json:"Status,omitempty" name:"Status"`
		Data      *NoticeContentTmpl `json:"Data,omitempty" name:"Data"`
		RequestId *string            `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DescribeNoticeContentTmplResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeNoticeContentTmplResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

func (c *Client) DescribeNoticeContentTmpl(request *DescribeNoticeContentTmplRequest) (*DescribeNoticeContentTmplResponse, error) {
	if request == nil {
		request = NewDescribeNoticeContentTmplRequest()
	}
	resp := &DescribeNoticeContentTmplResponse{BaseResponse: &tchttp.BaseResponse{}}
	err := c.Send(request, resp)
	return resp, err
}

type DescribeNoticeContentTmplsRequest struct {
	*tchttp.BaseRequest
	Command *DescribeNoticeContentTmplsCommand `json:"Command,omitempty" name:"Command"`
}

func NewDescribeNoticeContentTmplsRequest() *DescribeNoticeContentTmplsRequest {
	r := &DescribeNoticeContentTmplsRequest{BaseRequest: &tchttp.BaseRequest{}}
	r.Init().WithApiInfo("infrastore", APIVersion, "DescribeNoticeContentTmpls")
	return r
}

func (r *DescribeNoticeContentTmplsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeNoticeContentTmplsRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeNoticeContentTmplsResponse struct {
	*tchttp.BaseResponse
	Response *struct {
		Status    *int64                          `json:"Status,omitempty" name:"Status"`
		Data      *DescribeNoticeContentTmplsData `json:"Data,omitempty" name:"Data"`
		RequestId *string                         `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DescribeNoticeContentTmplsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeNoticeContentTmplsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

func (c *Client) DescribeNoticeContentTmpls(request *DescribeNoticeContentTmplsRequest) (*DescribeNoticeContentTmplsResponse, error) {
	if request == nil {
		request = NewDescribeNoticeContentTmplsRequest()
	}
	resp := &DescribeNoticeContentTmplsResponse{BaseResponse: &tchttp.BaseResponse{}}
	err := c.Send(request, resp)
	return resp, err
}

type ModifyNoticeContentTmplRequest struct {
	*tchttp.BaseRequest
	Id      *string            `json:"Id,omitempty" name:"Id"`
	Command *NoticeContentTmpl `json:"Command,omitempty" name:"Command"`
}

func NewModifyNoticeContentTmplRequest() *ModifyNoticeContentTmplRequest {
	r := &ModifyNoticeContentTmplRequest{BaseRequest: &tchttp.BaseRequest{}}
	r.Init().WithApiInfo("infrastore", APIVersion, "ModifyNoticeContentTmpl")
	return r
}

func (r *ModifyNoticeContentTmplRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyNoticeContentTmplRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyNoticeContentTmplResponse struct {
	*tchttp.BaseResponse
	Response *struct {
		Status    *int64             `json:"Status,omitempty" name:"Status"`
		Data      *NoticeContentTmpl `json:"Data,omitempty" name:"Data"`
		RequestId *string            `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *ModifyNoticeContentTmplResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyNoticeContentTmplResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

func (c *Client) ModifyNoticeContentTmpl(request *ModifyNoticeContentTmplRequest) (*ModifyNoticeContentTmplResponse, error) {
	if request == nil {
		request = NewModifyNoticeContentTmplRequest()
	}
	resp := &ModifyNoticeContentTmplResponse{BaseResponse: &tchttp.BaseResponse{}}
	err := c.Send(request, resp)
	return resp, err
}

type DeleteNoticeContentTmplsRequest struct {
	*tchttp.BaseRequest
	Params *BatchDeleteIds `json:"Params,omitempty" name:"Params"`
}

func NewDeleteNoticeContentTmplsRequest() *DeleteNoticeContentTmplsRequest {
	r := &DeleteNoticeContentTmplsRequest{BaseRequest: &tchttp.BaseRequest{}}
	r.Init().WithApiInfo("infrastore", APIVersion, "DeleteNoticeContentTmpls")
	return r
}

func (r *DeleteNoticeContentTmplsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteNoticeContentTmplsRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteNoticeContentTmplsResponse struct {
	*tchttp.BaseResponse
	Response *struct {
		Status    *int64 `json:"Status,omitempty" name:"Status"`
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DeleteNoticeContentTmplsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteNoticeContentTmplsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

func (c *Client) DeleteNoticeContentTmpls(request *DeleteNoticeContentTmplsRequest) (*DeleteNoticeContentTmplsResponse, error) {
	if request == nil {
		request = NewDeleteNoticeContentTmplsRequest()
	}
	resp := &DeleteNoticeContentTmplsResponse{BaseResponse: &tchttp.BaseResponse{}}
	err := c.Send(request, resp)
	return resp, err
}
