import { create } from 'zustand';
import { listen } from '@tauri-apps/api/event';

interface MetricsState {
  cpuUsage: number;
  ramUsage: number;
  totalKeys: number;
  startListening: () => void;
}

export const useMetricsStore = create<MetricsState>((set) => {
  let isListening = false;

  return {
    cpuUsage: 0,
    ramUsage: 0,
    totalKeys: 0,
    startListening: async () => {
      if (isListening) return;
      isListening = true;

      await listen('metrics_update', (event: any) => {
        const payload = event.payload;
        set({
          cpuUsage: payload.cpuUsage,
          ramUsage: payload.ramUsage,
          totalKeys: payload.totalKeys,
        });
      });
    },
  };
});
