package ncp

import (
	"fmt"
	"ncp-lb-monitor/backend/models"
)

func (c *Client) GetTargets(targetGroupNo string) ([]models.Target, error) {
	var response models.TargetListResponse

	path := fmt.Sprintf("/vloadbalancer/v2/getTargetList?targetGroupNo=%s", targetGroupNo)

	if err := c.request("GET", path, &response); err != nil {
		return nil, fmt.Errorf("타겟 목록 조회 실패: %w", err)
	}

	if response.ReturnCode != "0" {
		return nil, fmt.Errorf("API 오류: %s (code: %s)", response.ReturnMessage, response.ReturnCode)
	}

	return response.TargetList, nil
}

func (c *Client) GetHealthCheckStatus(targetGroupNo string) ([]models.HealthCheckStatus, error) {
	targets, err := c.GetTargets(targetGroupNo)
	if err != nil {
		return nil, fmt.Errorf("헬스체크 상태 조회 실패 (타겟 조회 에러): %w", err)
	}

	healthCheckStatusList := make([]models.HealthCheckStatus, len(targets))
	for i, target := range targets {
		healthCheckStatusList[i] = models.HealthCheckStatus{
			TargetNo:           target.TargetNo,
			ServerInstanceNo:   target.TargetNo,
			ServerName:         target.TargetName,
			PrivateIp:          target.TargetIp,
			TargetPort:         target.TargetPort,
			TargetHealthStatus: target.HealthCheckStatus,
			LastCheckedTime:    "",
		}
	}

	return healthCheckStatusList, nil
}
