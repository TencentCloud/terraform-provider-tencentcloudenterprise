package v20190116

import (
	"encoding/json"
	"testing"
)

func TestListGroupsResponseFlexibleUnmarshal(t *testing.T) {
	t.Run("string total and numeric fields", func(t *testing.T) {
		payload := `{"Response":{"TotalNum":"2","GroupInfo":[{"GroupId":"101","GroupName":"grp-a","Channel":"3","GroupType":"0","Remark":"r1"}],"RequestId":"req-1"}}`
		var resp ListGroupsResponse
		if err := json.Unmarshal([]byte(payload), &resp); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.Response == nil || resp.Response.TotalNum == nil || *resp.Response.TotalNum != 2 {
			t.Fatalf("expected TotalNum=2, got %#v", resp.Response)
		}
		if len(resp.Response.GroupInfo) != 1 {
			t.Fatalf("expected 1 group, got %d", len(resp.Response.GroupInfo))
		}
		g := resp.Response.GroupInfo[0]
		if g.GroupId == nil || *g.GroupId != 101 || g.Channel == nil || *g.Channel != 3 || g.GroupType == nil || *g.GroupType != 0 {
			t.Fatalf("unexpected group fields: %#v", g)
		}
	})

	t.Run("numeric total and fields", func(t *testing.T) {
		payload := `{"Response":{"TotalNum":3,"GroupInfo":[{"GroupId":202,"GroupName":"grp-b","Channel":1,"GroupType":1}],"RequestId":"req-2"}}`
		var resp ListGroupsResponse
		if err := json.Unmarshal([]byte(payload), &resp); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.Response.TotalNum == nil || *resp.Response.TotalNum != 3 {
			t.Fatalf("expected TotalNum=3, got %#v", resp.Response.TotalNum)
		}
		g := resp.Response.GroupInfo[0]
		if g.GroupId == nil || *g.GroupId != 202 || g.Channel == nil || *g.Channel != 1 || g.GroupType == nil || *g.GroupType != 1 {
			t.Fatalf("unexpected group fields: %#v", g)
		}
	})

	t.Run("empty string and null", func(t *testing.T) {
		for _, total := range []string{`""`, `null`} {
			payload := `{"Response":{"TotalNum":` + total + `,"GroupInfo":[],"RequestId":"req-3"}}`
			var resp ListGroupsResponse
			if err := json.Unmarshal([]byte(payload), &resp); err != nil {
				t.Fatalf("unexpected error for %s: %v", total, err)
			}
			if resp.Response.TotalNum != nil {
				t.Fatalf("expected nil TotalNum for %s, got %v", total, *resp.Response.TotalNum)
			}
		}
	})
}

func TestOtherCAMListResponsesFlexibleTotalNum(t *testing.T) {
	cases := []struct {
		name      string
		unmarshal func([]byte) error
	}{
		{"ListPoliciesResponse", func(b []byte) error {
			var r ListPoliciesResponse
			if err := json.Unmarshal(b, &r); err != nil {
				return err
			}
			if r.Response.TotalNum == nil || *r.Response.TotalNum != 5 {
				t.Fatalf("ListPoliciesResponse TotalNum mismatch: %#v", r.Response.TotalNum)
			}
			return nil
		}},
		{"DescribeRoleListResponse", func(b []byte) error {
			var r DescribeRoleListResponse
			if err := json.Unmarshal(b, &r); err != nil {
				return err
			}
			if r.Response.TotalNum == nil || *r.Response.TotalNum != 5 {
				t.Fatalf("DescribeRoleListResponse TotalNum mismatch: %#v", r.Response.TotalNum)
			}
			return nil
		}},
		{"ListAttachedGroupPoliciesResponse", func(b []byte) error {
			var r ListAttachedGroupPoliciesResponse
			if err := json.Unmarshal(b, &r); err != nil {
				return err
			}
			if r.Response.TotalNum == nil || *r.Response.TotalNum != 5 {
				t.Fatalf("ListAttachedGroupPoliciesResponse TotalNum mismatch: %#v", r.Response.TotalNum)
			}
			return nil
		}},
		{"ListAttachedRolePoliciesResponse", func(b []byte) error {
			var r ListAttachedRolePoliciesResponse
			if err := json.Unmarshal(b, &r); err != nil {
				return err
			}
			if r.Response.TotalNum == nil || *r.Response.TotalNum != 5 {
				t.Fatalf("ListAttachedRolePoliciesResponse TotalNum mismatch: %#v", r.Response.TotalNum)
			}
			return nil
		}},
		{"ListAttachedUserAllPoliciesResponse", func(b []byte) error {
			var r ListAttachedUserAllPoliciesResponse
			if err := json.Unmarshal(b, &r); err != nil {
				return err
			}
			if r.Response.TotalNum == nil || *r.Response.TotalNum != 5 {
				t.Fatalf("ListAttachedUserAllPoliciesResponse TotalNum mismatch: %#v", r.Response.TotalNum)
			}
			return nil
		}},
		{"ListEntitiesForPolicyResponse", func(b []byte) error {
			var r ListEntitiesForPolicyResponse
			if err := json.Unmarshal(b, &r); err != nil {
				return err
			}
			if r.Response.TotalNum == nil || *r.Response.TotalNum != 5 {
				t.Fatalf("ListEntitiesForPolicyResponse TotalNum mismatch: %#v", r.Response.TotalNum)
			}
			return nil
		}},
		{"ListUsersForGroupResponse", func(b []byte) error {
			var r ListUsersForGroupResponse
			if err := json.Unmarshal(b, &r); err != nil {
				return err
			}
			if r.Response.TotalNum == nil || *r.Response.TotalNum != 5 {
				t.Fatalf("ListUsersForGroupResponse TotalNum mismatch: %#v", r.Response.TotalNum)
			}
			return nil
		}},
		{"ListUsersForPolicyResponse", func(b []byte) error {
			var r ListUsersForPolicyResponse
			if err := json.Unmarshal(b, &r); err != nil {
				return err
			}
			if r.Response.TotalNum == nil || *r.Response.TotalNum != 5 {
				t.Fatalf("ListUsersForPolicyResponse TotalNum mismatch: %#v", r.Response.TotalNum)
			}
			return nil
		}},
	}

	for _, tc := range cases {
		for _, total := range []string{`"5"`, `5`} {
			t.Run(tc.name+"/"+total, func(t *testing.T) {
				payload := []byte(`{"Response":{"TotalNum":` + total + `,"RequestId":"req"}}`)
				if err := tc.unmarshal(payload); err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			})
		}
	}
}

func TestApiKeyFlexibleUnmarshal(t *testing.T) {
	cases := []string{
		`{"SecretId":"AKID1","SecretKey":"SK1","CreateTime":"1763544527","Status":"2","Source":"0","Remark":"test"}`,
		`{"SecretId":"AKID1","SecretKey":"SK1","CreateTime":1763544527,"Status":2,"Source":0,"Remark":"test"}`,
	}
	for _, payload := range cases {
		var k ApiKey
		if err := json.Unmarshal([]byte(payload), &k); err != nil {
			t.Fatalf("unexpected error for %s: %v", payload, err)
		}
		if k.SecretId == nil || *k.SecretId != "AKID1" ||
			k.SecretKey == nil || *k.SecretKey != "SK1" ||
			k.CreateTime == nil || *k.CreateTime != 1763544527 ||
			k.Status == nil || *k.Status != 2 ||
			k.Source == nil || *k.Source != 0 ||
			k.Remark == nil || *k.Remark != "test" {
			t.Fatalf("unexpected ApiKey: %#v", k)
		}
	}
}
