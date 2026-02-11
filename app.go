package main

import (
	"context"
	"fmt"
	"log"

	"ncp-lb-monitor/backend/config"
	"ncp-lb-monitor/backend/models"
	"ncp-lb-monitor/backend/ncp"
)

type App struct {
	ctx       context.Context
	config    *config.Config
	ncpClient *ncp.Client
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("설정 로드 실패: %v", err)
	}
	a.config = cfg

	a.ncpClient = ncp.NewClient(
		cfg.NCP.AccessKey,
		cfg.NCP.SecretKey,
		cfg.NCP.Region,
	)

	log.Printf("설정 로드 완료 - Region: %s", cfg.NCP.Region)
}

func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

func (a *App) GetHealthCheckIntervalMs() int {
	if a.config == nil || a.config.Monitoring.HealthCheckIntervalMs <= 0 {
		return 5000
	}
	return a.config.Monitoring.HealthCheckIntervalMs
}

func (a *App) GetLoadBalancers() ([]models.LoadBalancerInstance, error) {
	log.Println("로드밸런서 목록 조회 시작")

	lbs, err := a.ncpClient.GetLoadBalancers()
	if err != nil {
		log.Printf("로드밸런서 목록 조회 실패: %v", err)
		return nil, err
	}

	log.Printf("로드밸런서 %d개 조회 완료", len(lbs))
	return lbs, nil
}

func (a *App) GetTargetGroups(loadBalancerInstanceNo string) ([]models.TargetGroup, error) {
	log.Printf("타겟 그룹 목록 조회 시작 - LB: %s", loadBalancerInstanceNo)

	targetGroups, err := a.ncpClient.GetTargetGroups(loadBalancerInstanceNo)
	if err != nil {
		log.Printf("타겟 그룹 목록 조회 실패: %v", err)
		return nil, err
	}

	log.Printf("타겟 그룹 %d개 조회 완료", len(targetGroups))
	return targetGroups, nil
}

func (a *App) GetTargets(targetGroupNo string) ([]models.Target, error) {
	log.Printf("타겟 목록 조회 시작 - TargetGroup: %s", targetGroupNo)

	targets, err := a.ncpClient.GetTargets(targetGroupNo)
	if err != nil {
		log.Printf("타겟 목록 조회 실패: %v", err)
		return nil, err
	}

	log.Printf("타겟 %d개 조회 완료", len(targets))
	return targets, nil
}

func (a *App) GetHealthCheckStatus(targetGroupNo string) ([]models.HealthCheckStatus, error) {
	log.Printf("헬스체크 상태 조회 시작 - TargetGroup: %s", targetGroupNo)

	healthCheckStatus, err := a.ncpClient.GetHealthCheckStatus(targetGroupNo)
	if err != nil {
		log.Printf("헬스체크 상태 조회 실패: %v", err)
		return nil, err
	}

	log.Printf("헬스체크 상태 %d개 조회 완료", len(healthCheckStatus))
	return healthCheckStatus, nil
}
