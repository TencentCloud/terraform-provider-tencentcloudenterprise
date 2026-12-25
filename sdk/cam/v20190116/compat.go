package v20190116

import (
	"bytes"
	"encoding/json"
	"strconv"
)

// parseFlexibleUint64 accepts both JSON numbers and quoted numeric strings.
// Empty strings and JSON null decode to nil.
func parseFlexibleUint64(raw json.RawMessage) (*uint64, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return nil, err
		}
		if s == "" {
			return nil, nil
		}
		v, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			return nil, err
		}
		return &v, nil
	}
	var v uint64
	if err := json.Unmarshal(trimmed, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// parseFlexibleInt64 accepts both JSON numbers and quoted numeric strings.
// Empty strings and JSON null decode to nil.
func parseFlexibleInt64(raw json.RawMessage) (*int64, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return nil, err
		}
		if s == "" {
			return nil, nil
		}
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return nil, err
		}
		return &v, nil
	}
	var v int64
	if err := json.Unmarshal(trimmed, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

func (g *GroupInfo) UnmarshalJSON(data []byte) error {
	var raw struct {
		GroupId    json.RawMessage    `json:"GroupId,omitempty"`
		GroupName  *string            `json:"GroupName,omitempty"`
		Channel    json.RawMessage    `json:"Channel,omitempty"`
		Remark     *string            `json:"Remark,omitempty"`
		CreateTime *string            `json:"CreateTime,omitempty"`
		UserInfo   []*GroupMemberInfo `json:"UserInfo,omitempty"`
		GroupType  json.RawMessage    `json:"GroupType,omitempty"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	groupId, err := parseFlexibleUint64(raw.GroupId)
	if err != nil {
		return err
	}
	channel, err := parseFlexibleInt64(raw.Channel)
	if err != nil {
		return err
	}
	groupType, err := parseFlexibleInt64(raw.GroupType)
	if err != nil {
		return err
	}
	g.GroupId = groupId
	g.GroupName = raw.GroupName
	g.Channel = channel
	g.Remark = raw.Remark
	g.CreateTime = raw.CreateTime
	g.UserInfo = raw.UserInfo
	g.GroupType = groupType
	return nil
}

func (r *ListGroupsResponse) UnmarshalJSON(data []byte) error {
	var raw struct {
		Response *struct {
			TotalNum  json.RawMessage `json:"TotalNum,omitempty"`
			GroupInfo []*GroupInfo    `json:"GroupInfo,omitempty"`
			RequestId *string         `json:"RequestId,omitempty"`
		} `json:"Response"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw.Response == nil {
		r.Response = nil
		return nil
	}
	totalNum, err := parseFlexibleUint64(raw.Response.TotalNum)
	if err != nil {
		return err
	}
	r.Response = &struct {
		// 用户组总数。

		TotalNum *uint64 `json:"TotalNum,omitempty" name:"TotalNum"`
		// 用户组数组信息。

		GroupInfo []*GroupInfo `json:"GroupInfo,omitempty" name:"GroupInfo"`
		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	}{
		TotalNum:  totalNum,
		GroupInfo: raw.Response.GroupInfo,
		RequestId: raw.Response.RequestId,
	}
	return nil
}

func (r *ListPoliciesResponse) UnmarshalJSON(data []byte) error {
	var raw struct {
		Response *struct {
			TotalNum        json.RawMessage `json:"TotalNum,omitempty"`
			List            []*StrategyInfo `json:"List,omitempty"`
			ServiceTypeList []*string       `json:"ServiceTypeList,omitempty"`
			RequestId       *string         `json:"RequestId,omitempty"`
		} `json:"Response"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw.Response == nil {
		r.Response = nil
		return nil
	}
	totalNum, err := parseFlexibleUint64(raw.Response.TotalNum)
	if err != nil {
		return err
	}
	r.Response = &struct {
		// 策略总数

		TotalNum *uint64 `json:"TotalNum,omitempty" name:"TotalNum"`
		// 策略数组，数组每个成员包括 policyId、policyName、addTime、type、description、 createMode 字段。其中：
		// policyId：策略 id
		// policyName：策略名
		// addTime：策略创建时间
		// type：1 表示自定义策略，2 表示预设策略
		// description：策略描述
		// createMode：1 表示按业务权限创建的策略，其他值表示可以查看策略语法和通过策略语法更新策略
		// Attachments: 关联的用户数
		// ServiceType: 策略关联的产品
		// IsAttached: 当需要查询标记实体是否已经关联策略时不为null。0表示未关联策略，1表示已关联策略

		List []*StrategyInfo `json:"List,omitempty" name:"List"`
		// 服务列表

		ServiceTypeList []*string `json:"ServiceTypeList,omitempty" name:"ServiceTypeList"`
		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	}{
		TotalNum:        totalNum,
		List:            raw.Response.List,
		ServiceTypeList: raw.Response.ServiceTypeList,
		RequestId:       raw.Response.RequestId,
	}
	return nil
}

func (r *DescribeRoleListResponse) UnmarshalJSON(data []byte) error {
	var raw struct {
		Response *struct {
			List      []*RoleInfo     `json:"List,omitempty"`
			TotalNum  json.RawMessage `json:"TotalNum,omitempty"`
			RequestId *string         `json:"RequestId,omitempty"`
		} `json:"Response"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw.Response == nil {
		r.Response = nil
		return nil
	}
	totalNum, err := parseFlexibleUint64(raw.Response.TotalNum)
	if err != nil {
		return err
	}
	r.Response = &struct {
		// 角色详情列表。

		List []*RoleInfo `json:"List,omitempty" name:"List"`
		// 角色总数

		TotalNum *uint64 `json:"TotalNum,omitempty" name:"TotalNum"`
		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	}{
		List:      raw.Response.List,
		TotalNum:  totalNum,
		RequestId: raw.Response.RequestId,
	}
	return nil
}

func (r *ListAttachedGroupPoliciesResponse) UnmarshalJSON(data []byte) error {
	var raw struct {
		Response *struct {
			TotalNum  json.RawMessage     `json:"TotalNum,omitempty"`
			List      []*AttachPolicyInfo `json:"List,omitempty"`
			RequestId *string             `json:"RequestId,omitempty"`
		} `json:"Response"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw.Response == nil {
		r.Response = nil
		return nil
	}
	totalNum, err := parseFlexibleUint64(raw.Response.TotalNum)
	if err != nil {
		return err
	}
	r.Response = &struct {
		// 策略总数

		TotalNum *uint64 `json:"TotalNum,omitempty" name:"TotalNum"`
		// 策略列表

		List []*AttachPolicyInfo `json:"List,omitempty" name:"List"`
		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	}{
		TotalNum:  totalNum,
		List:      raw.Response.List,
		RequestId: raw.Response.RequestId,
	}
	return nil
}

func (r *ListAttachedRolePoliciesResponse) UnmarshalJSON(data []byte) error {
	var raw struct {
		Response *struct {
			List      []*AttachedPolicyOfRole `json:"List,omitempty"`
			TotalNum  json.RawMessage         `json:"TotalNum,omitempty"`
			RequestId *string                 `json:"RequestId,omitempty"`
		} `json:"Response"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw.Response == nil {
		r.Response = nil
		return nil
	}
	totalNum, err := parseFlexibleUint64(raw.Response.TotalNum)
	if err != nil {
		return err
	}
	r.Response = &struct {
		// 角色关联的策略列表

		List []*AttachedPolicyOfRole `json:"List,omitempty" name:"List"`
		// 角色关联的策略总数

		TotalNum *uint64 `json:"TotalNum,omitempty" name:"TotalNum"`
		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	}{
		List:      raw.Response.List,
		TotalNum:  totalNum,
		RequestId: raw.Response.RequestId,
	}
	return nil
}

func (r *ListAttachedUserAllPoliciesResponse) UnmarshalJSON(data []byte) error {
	var raw struct {
		Response *struct {
			PolicyList []*AttachedUserPolicy `json:"PolicyList,omitempty"`
			TotalNum   json.RawMessage       `json:"TotalNum,omitempty"`
			RequestId  *string               `json:"RequestId,omitempty"`
		} `json:"Response"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw.Response == nil {
		r.Response = nil
		return nil
	}
	totalNum, err := parseFlexibleUint64(raw.Response.TotalNum)
	if err != nil {
		return err
	}
	r.Response = &struct {
		// 策略列表数据

		PolicyList []*AttachedUserPolicy `json:"PolicyList,omitempty" name:"PolicyList"`
		// 策略总数

		TotalNum *uint64 `json:"TotalNum,omitempty" name:"TotalNum"`
		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	}{
		PolicyList: raw.Response.PolicyList,
		TotalNum:   totalNum,
		RequestId:  raw.Response.RequestId,
	}
	return nil
}

func (r *ListEntitiesForPolicyResponse) UnmarshalJSON(data []byte) error {
	var raw struct {
		Response *struct {
			TotalNum  json.RawMessage         `json:"TotalNum,omitempty"`
			List      []*AttachEntityOfPolicy `json:"List,omitempty"`
			RequestId *string                 `json:"RequestId,omitempty"`
		} `json:"Response"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw.Response == nil {
		r.Response = nil
		return nil
	}
	totalNum, err := parseFlexibleUint64(raw.Response.TotalNum)
	if err != nil {
		return err
	}
	r.Response = &struct {
		// 实体总数

		TotalNum *uint64 `json:"TotalNum,omitempty" name:"TotalNum"`
		// 实体列表

		List []*AttachEntityOfPolicy `json:"List,omitempty" name:"List"`
		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	}{
		TotalNum:  totalNum,
		List:      raw.Response.List,
		RequestId: raw.Response.RequestId,
	}
	return nil
}

func (r *ListUsersForGroupResponse) UnmarshalJSON(data []byte) error {
	var raw struct {
		Response *struct {
			TotalNum json.RawMessage  `json:"TotalNum,omitempty"`
			UserInfo []*GroupUserInfo `json:"UserInfo,omitempty"`
			RequestId *string         `json:"RequestId,omitempty"`
		} `json:"Response"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw.Response == nil {
		r.Response = nil
		return nil
	}
	totalNum, err := parseFlexibleInt64(raw.Response.TotalNum)
	if err != nil {
		return err
	}
	r.Response = &struct {
		// 用户数量

		TotalNum *int64 `json:"TotalNum,omitempty" name:"TotalNum"`
		// 用户信息列表

		UserInfo []*GroupUserInfo `json:"UserInfo,omitempty" name:"UserInfo"`
		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	}{
		TotalNum:  totalNum,
		UserInfo:  raw.Response.UserInfo,
		RequestId: raw.Response.RequestId,
	}
	return nil
}

func (r *ListUsersForPolicyResponse) UnmarshalJSON(data []byte) error {
	var raw struct {
		Response *struct {
			TotalNum  json.RawMessage `json:"TotalNum,omitempty"`
			List      []*UserList     `json:"List,omitempty"`
			RequestId *string         `json:"RequestId,omitempty"`
		} `json:"Response"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw.Response == nil {
		r.Response = nil
		return nil
	}
	totalNum, err := parseFlexibleUint64(raw.Response.TotalNum)
	if err != nil {
		return err
	}
	r.Response = &struct {
		// 总数

		TotalNum *uint64 `json:"TotalNum,omitempty" name:"TotalNum"`
		// 子账号列表

		List []*UserList `json:"List,omitempty" name:"List"`
		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	}{
		TotalNum:  totalNum,
		List:      raw.Response.List,
		RequestId: raw.Response.RequestId,
	}
	return nil
}

func (a *ApiKey) UnmarshalJSON(data []byte) error {
	var raw struct {
		SecretId   *string         `json:"SecretId,omitempty"`
		SecretKey  *string         `json:"SecretKey,omitempty"`
		CreateTime json.RawMessage `json:"CreateTime,omitempty"`
		Status     json.RawMessage `json:"Status,omitempty"`
		Source     json.RawMessage `json:"Source,omitempty"`
		Remark     *string         `json:"Remark,omitempty"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	createTime, err := parseFlexibleUint64(raw.CreateTime)
	if err != nil {
		return err
	}
	status, err := parseFlexibleUint64(raw.Status)
	if err != nil {
		return err
	}
	source, err := parseFlexibleUint64(raw.Source)
	if err != nil {
		return err
	}
	a.SecretId = raw.SecretId
	a.SecretKey = raw.SecretKey
	a.CreateTime = createTime
	a.Status = status
	a.Source = source
	a.Remark = raw.Remark
	return nil
}
