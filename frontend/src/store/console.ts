import { create } from 'zustand';
import { ConsoleLog } from '../types';

interface ConsoleStore {
    logs: ConsoleLog[];
    addLog: (type: ConsoleLog['type'], message: string, detail?: string) => void;
    clear: () => void;
}

export const useConsoleStore = create<ConsoleStore>((set) => ({
    logs: [],
    addLog: (type, message, detail) => {
        const log: ConsoleLog = {
            timestamp: new Date().toLocaleString('ko-KR'),
            type,
            message,
            detail,
        };
        set((state) => ({
            logs: [...state.logs.slice(-49), log], // 최근 50개만 유지
        }));
    },
    clear: () => set({ logs: [] }),
}));