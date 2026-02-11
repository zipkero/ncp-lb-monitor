import React, { useEffect, useState } from 'react';
import { Target } from '../types';
import { useConsoleStore } from '../store/console';
import { GetTargetGroups } from '../../wailsjs/go/main/App';
import './List.css';

interface Props {
    lbId: string;
    lbName: string;
    onSelect: (target: Target) => void;
    onBack: () => void;
}

export const TargetList: React.FC<Props> = ({ lbId, lbName, onSelect, onBack }) => {
    const [targets, setTargets] = useState<Target[]>([]);
    const [loading, setLoading] = useState(false);
    const addLog = useConsoleStore(state => state.addLog);

    useEffect(() => {
        loadTargets();
    }, [lbId]);

    const loadTargets = async () => {
        setLoading(true);
        addLog('info', `타겟 그룹 조회 시작... (LB: ${lbId})`);

        try {
            const result = await GetTargetGroups(lbId);
            setTargets(result || []);
            addLog('success', `타겟 그룹 ${result?.length || 0}개 조회 완료`);
        } catch (error) {
            addLog('error', '타겟 그룹 조회 실패', String(error));
            setTargets([]);
        } finally {
            setLoading(false);
        }
    };

    return (
        <div className="list-container">
            <div className="list-header">
                <div className="header-title">
                    <div className="breadcrumb">
                    {lbName} &gt; Target Group 목록
                </div>
                </div>
                <div className="header-actions">
                    <button onClick={onBack} className="refresh-btn">
                        ← 뒤로
                    </button>
                    <button onClick={loadTargets} disabled={loading} className="refresh-btn">
                        {loading ? '로딩중...' : '새로고침'}
                    </button>
                </div>
            </div>

            <div className="list-content">
                {targets.map(target => (
                    <div key={target.targetGroupNo} className="list-item" onClick={() => onSelect(target)}>
                        <div className="item-header">
                            <h3>{target.targetGroupName}</h3>
                        </div>
                        <div className="item-details">
                            <span>No: {target.targetGroupNo}</span>
                            <span>프로토콜: {target.targetGroupProtocolType.codeName}</span>
                            <span>포트: {target.targetGroupPort}</span>
                            <span>알고리즘: {target.algorithmType.codeName}</span>
                        </div>
                    </div>
                ))}
            </div>
        </div>
    );
};
