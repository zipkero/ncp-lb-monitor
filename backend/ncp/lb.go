package ncp

import (
	"fmt"
	"ncp-lb-monitor/backend/models"
)

func (c *Client) GetLoadBalancers() ([]models.LoadBalancerInstance, error) {
	var response models.LoadBalancerInstanceListResponse

	path := "/vloadbalancer/v2/getLoadBalancerInstanceList"

	if err := c.request("GET", path, &response); err != nil {
		return nil, fmt.Errorf("로드밸런서 목록 조회 실패: %w", err)
	}

	if response.ReturnCode != "0" {
		return nil, fmt.Errorf("API 오류: %s (code: %s)", response.ReturnMessage, response.ReturnCode)
	}

	return response.LoadBalancerInstanceList, nil
}
