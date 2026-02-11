import React, { useState, useRef } from 'react';
import { Console } from './components/Console';
import { LBList } from './components/LBList';
import { TargetList } from './components/TargetList';
import { ServerList } from './components/ServerList';
import { LoadBalancer, Target } from './types';
import './App.css';

type View = 'lb' | 'target' | 'server';

function App() {
    const [currentView, setCurrentView] = useState<View>('lb');
    const [selectedLB, setSelectedLB] = useState<LoadBalancer | null>(null);
    const [selectedTarget, setSelectedTarget] = useState<Target | null>(null);
    const [consoleHeight, setConsoleHeight] = useState(200);
    const [isResizing, setIsResizing] = useState(false);
    const containerRef = useRef<HTMLDivElement>(null);

    const handleLBSelect = (lb: LoadBalancer) => {
        setSelectedLB(lb);
        setCurrentView('target');
    };

    const handleTargetSelect = (target: Target) => {
        setSelectedTarget(target);
        setCurrentView('server');
    };

    const handleBack = () => {
        if (currentView === 'server') {
            setCurrentView('target');
            setSelectedTarget(null);
        } else if (currentView === 'target') {
            setCurrentView('lb');
            setSelectedLB(null);
        }
    };

    const handleMouseDown = (e: React.MouseEvent) => {
        setIsResizing(true);
        e.preventDefault();
    };

    const handleMouseMove = (e: MouseEvent) => {
        if (!isResizing || !containerRef.current) return;

        const containerRect = containerRef.current.getBoundingClientRect();
        const newHeight = containerRect.bottom - e.clientY;

        // 최소 100px, 최대 500px로 제한
        if (newHeight >= 100 && newHeight <= 500) {
            setConsoleHeight(newHeight);
        }
    };

    const handleMouseUp = () => {
        setIsResizing(false);
    };

    React.useEffect(() => {
        if (isResizing) {
            document.addEventListener('mousemove', handleMouseMove);
            document.addEventListener('mouseup', handleMouseUp);
            return () => {
                document.removeEventListener('mousemove', handleMouseMove);
                document.removeEventListener('mouseup', handleMouseUp);
            };
        }
    }, [isResizing]);

    return (
        <div className="app" ref={containerRef}>
            <div className="main-content" style={{ height: `calc(100vh - ${consoleHeight}px)` }}>
                {currentView === 'lb' && <LBList onSelect={handleLBSelect} />}
                {currentView === 'target' && selectedLB && (
                    <TargetList
                        lbId={selectedLB.loadBalancerInstanceNo}
                        lbName={selectedLB.loadBalancerName}
                        onSelect={handleTargetSelect}
                        onBack={handleBack}
                    />
                )}
                {currentView === 'server' && selectedTarget && selectedLB && (
                    <ServerList
                        targetId={selectedTarget.targetGroupNo}
                        lbName={selectedLB.loadBalancerName}
                        targetName={selectedTarget.targetGroupName}
                        onBack={handleBack}
                    />
                )}
            </div>
            <div
                className="resizer"
                onMouseDown={handleMouseDown}
            />
            <div style={{ height: `${consoleHeight}px` }}>
                <Console />
            </div>
        </div>
    );
}

export default App;