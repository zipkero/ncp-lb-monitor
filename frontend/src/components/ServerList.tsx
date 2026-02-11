import React, { useEffect, useState } from 'react';
import { Server, HealthStatus } from '../types';
import { useConsoleStore } from '../store/console';
import { GetTargets, GetHealthCheckStatus, GetHealthCheckIntervalMs } from '../../wailsjs/go/main/App';
import './List.css';

interface Props {
    targetId: string;
    lbName: string;
    targetName: string;
    onBack: () => void;
}

export const ServerList: React.FC<Props> = ({ targetId, lbName, targetName, onBack }) => {
    const [servers, setServers] = useState<Server[]>([]);
    const [healthStatus, setHealthStatus] = useState<HealthStatus[]>([]);
    const [loading, setLoading] = useState(false);
    const [monitoring, setMonitoring] = useState(false);
    const [healthCheckIntervalMs, setHealthCheckIntervalMs] = useState(5000);
    const addLog = useConsoleStore(state => state.addLog);

    useEffect(() => {
        loadHealthCheckInterval();
        loadServers();
        return () => setMonitoring(false);
    }, [targetId]);

    useEffect(() => {
        if (!monitoring) return;

        const interval = setInterval(() => {
            checkHealth();
        }, healthCheckIntervalMs);

        return () => clearInterval(interval);
    }, [monitoring, targetId, healthCheckIntervalMs]);

    const loadHealthCheckInterval = async () => {
        try {
            const intervalMs = await GetHealthCheckIntervalMs();
            if (intervalMs && intervalMs > 0) {
                setHealthCheckIntervalMs(intervalMs);
            }
        } catch (error) {
            addLog('info', '설정 정보 조회 실패', String(error));
        }
    };

    const loadServers = async () => {
        setLoading(true);
        addLog('info', `서버 목록 조회 시작... (Target: ${targetId})`);

        try {
            const result = await GetTargets(targetId);
            setServers(result || []);
            addLog('success', `서버 ${result?.length || 0}개 조회 완료`);

            // 초기 헬스체크 실행
            if (result && result.length > 0) {
                await checkHealth();
            }
        } catch (error) {
            addLog('error', '서버 조회 실패', String(error));
            setServers([]);
        } finally {
            setLoading(false);
        }
    };

    const checkHealth = async () => {
        addLog('info', '헬스체크 실행...');

        try {
            const result = await GetHealthCheckStatus(targetId);
            setHealthStatus(result || []);
            addLog('success', '헬스체크 완료');
        } catch (error) {
            addLog('error', '헬스체크 실패', String(error));
        }
    };

    const toggleMonitoring = () => {
        setMonitoring(!monitoring);
        addLog('info', monitoring ? '자동 헬스체크 중지' : `자동 헬스체크 시작 (${healthCheckIntervalMs}ms 간격)`);
    };

    const getHealthForServer = (server: Server): HealthStatus | undefined => {
        return healthStatus.find(h => h.targetNo === server.targetNo);
    };

    const getHealthClass = (code: string): string => {
        const upperCode = code.toUpperCase();
        if (upperCode === 'UP' || upperCode === 'HEALTHY') return 'healthy';
        if (upperCode === 'DOWN' || upperCode === 'UNHEALTHY') return 'unhealthy';
        return 'unknown';
    };

    return (
        <div className="list-container">
            <div className="list-header">
                <div className="header-title">
                    <div className="breadcrumb">
                    {lbName} &gt; {targetName}
                </div>
                </div>
                <div className="header-actions">
                    <button onClick={onBack} className="refresh-btn">
                        ← 뒤로
                    </button>
                    <button onClick={loadServers} disabled={loading} className="refresh-btn">
                        {loading ? '로딩중...' : '새로고침'}
                    </button>
                    <button
                        onClick={toggleMonitoring}
                        className={`monitor-btn ${monitoring ? 'active' : ''}`}
                    >
                        {monitoring ? '⏸ 모니터링 중지' : '▶ 모니터링 시작'}
                    </button>
                </div>
            </div>

            <div className="server-list">
                {servers.map(server => {
                    const health = getHealthForServer(server);
                    const healthCode = health?.targetHealthStatus.code || server.healthCheckStatus.code;

                    return (
                        <div key={server.targetNo} className="server-item">
                            <div className="server-info">
                                <h3>{server.targetName}</h3>
                                <div style={{ display: 'flex', gap: '20px' }}>
                                    <span className="server-ip">{server.targetIp}</span>
                                    <span className="server-response">{server.healthCheckResponse}</span>
                                </div>
                            </div>
                            <div className="health-status">
                                <span className={`health-indicator ${getHealthClass(healthCode)}`} />
                                <div className="health-detail">
                                    {health?.lastCheckedTime && (
                                        <span className="health-time">
                                            {new Date(health.lastCheckedTime).toLocaleTimeString('ko-KR')}
                                        </span>
                                    )}
                                </div>
                            </div>
                        </div>
                    );
                })}
            </div>
        </div>
    );
};
