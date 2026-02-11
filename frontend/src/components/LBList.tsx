import React, { useEffect, useState } from 'react';
import { LoadBalancer } from '../types';
import { useConsoleStore } from '../store/console';
import { GetLoadBalancers } from '../../wailsjs/go/main/App';
import './List.css';

interface Props {
    onSelect: (lb: LoadBalancer) => void;
}

export const LBList: React.FC<Props> = ({ onSelect }) => {
    const [lbs, setLbs] = useState<LoadBalancer[]>([]);
    const [loading, setLoading] = useState(false);
    const addLog = useConsoleStore(state => state.addLog);

    useEffect(() => {
        loadLBs();
    }, []);

    const loadLBs = async () => {
        setLoading(true);
        addLog('info', 'LB 목록 조회 시작...');

        try {
            const result = await GetLoadBalancers();
            setLbs(result || []);
            addLog('success', `LB ${result?.length || 0}개 조회 완료`);
        } catch (error) {
            addLog('error', 'LB 조회 실패', String(error));
            setLbs([]);
        } finally {
            setLoading(false);
        }
    };

    const getStatusClass = (code: string): string => {
        const upperCode = code.toUpperCase();
        if (upperCode === 'USED' || upperCode === 'RUNNING') return 'healthy';
        if (upperCode === 'CREATING' || upperCode === 'CHANGING') return 'unknown';
        return 'unhealthy';
    };

    return (
        <div className="list-container">
            <div className="list-header">
                <div className="header-title">
                    <h2>Load Balancer 목록</h2>
                </div>
                <div className="header-actions">
                    <button onClick={loadLBs} disabled={loading} className="refresh-btn">
                        {loading ? '로딩중...' : '새로고침'}
                </button>
                </div>
            </div>

            <div className="list-content">
                {lbs.map(lb => (
                    <div key={lb.loadBalancerInstanceNo} className="list-item" onClick={() => onSelect(lb)}>
                        <div className="item-header">
                            <h3>{lb.loadBalancerName}</h3>
                            <span className={`health-indicator ${getStatusClass(lb.loadBalancerInstanceStatus.code)}`} />
                        </div>
                        <div className="item-details">
                            <span>No: {lb.loadBalancerInstanceNo}</span>
                            <span>타입: {lb.loadBalancerType.codeName}</span>
                            <span>도메인: {lb.loadBalancerDomain}</span>
                        </div>
                    </div>
                ))}
            </div>
        </div>
    );
};
