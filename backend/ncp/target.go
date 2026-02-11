package ncp

import (
	"fmt"
	"ncp-lb-monitor/backend/models"
)

func (c *Client) GetTargetGroups(loadBalancerInstanceNo string) ([]models.TargetGroup, error) {
	var response models.TargetGroupListResponse

	path := "/vloadbalancer/v2/getTargetGroupList"

	if err := c.request("GET", path, &response); err != nil {
		return nil, fmt.Errorf("타겟 그룹 목록 조회 실패: %w", err)
	}

	if response.ReturnCode != "0" {
		return nil, fmt.Errorf("API 오류: %s (code: %s)", response.ReturnMessage, response.ReturnCode)
	}

	var filteredList []models.TargetGroup
	for _, tg := range response.TargetGroupList {
		if tg.LoadBalancerInstanceNo == loadBalancerInstanceNo {
			filteredList = append(filteredList, tg)
		}
	}

	return filteredList, nil
}
