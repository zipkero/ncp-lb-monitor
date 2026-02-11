import React, { useEffect, useRef } from 'react';
import { useConsoleStore } from '../store/console';
import './Console.css';

export const Console: React.FC = () => {
    const { logs, clear } = useConsoleStore();
    const consoleEndRef = useRef<HTMLDivElement>(null);

    useEffect(() => {
        consoleEndRef.current?.scrollIntoView({ behavior: 'smooth' });
    }, [logs]);

    const getIcon = (type: string) => {
        switch (type) {
            case 'success': return '✓';
            case 'error': return '✗';
            default: return 'ℹ';
        }
    };

    return (
        <div className="console">
            <div className="console-header">
                <span>Console</span>
                <button onClick={clear} className="clear-btn">Clear</button>
            </div>
            <div className="console-content">
                {logs.map((log, idx) => (
                    <div key={idx} className={`log-entry log-${log.type}`}>
                        <span className="log-time">[{log.timestamp}]</span>
                        <span className="log-icon">{getIcon(log.type)}</span>
                        <span className="log-message">{log.message}</span>
                        {log.detail && <div className="log-detail">{log.detail}</div>}
                    </div>
                ))}
                <div ref={consoleEndRef} />
            </div>
        </div>
    );
};