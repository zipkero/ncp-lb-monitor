package main

import (
	"fmt"

	"ncp-lb-monitor/backend/config"
	"ncp-lb-monitor/backend/models"
	"ncp-lb-monitor/backend/ncp"
)

type App struct {
	config    *config.Config
	ncpClient *ncp.Client
}

func NewApp() *App {
	return &App{}
}

func (a *App) Init() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("설정 로드 실패: %w", err)
	}
	a.config = cfg

	a.ncpClient = ncp.NewClient(
		cfg.NCP.AccessKey,
		cfg.NCP.SecretKey,
		cfg.NCP.Region,
	)

	return nil
}

func (a *App) GetHealthCheckIntervalMs() int {
	if a.config == nil || a.config.Monitoring.HealthCheckIntervalMs <= 0 {
		return 5000
	}
	return a.config.Monitoring.HealthCheckIntervalMs
}

func (a *App) GetLoadBalancers() ([]models.LoadBalancerInstance, error) {
	return a.ncpClient.GetLoadBalancers()
}

func (a *App) GetTargetGroups(loadBalancerInstanceNo string) ([]models.TargetGroup, error) {
	return a.ncpClient.GetTargetGroups(loadBalancerInstanceNo)
}

func (a *App) GetTargets(targetGroupNo string) ([]models.Target, error) {
	return a.ncpClient.GetTargets(targetGroupNo)
}

func (a *App) GetHealthCheckStatus(targetGroupNo string) ([]models.HealthCheckStatus, error) {
	return a.ncpClient.GetHealthCheckStatus(targetGroupNo)
}
