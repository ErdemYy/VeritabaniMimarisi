import { useMetricsStore } from '../store/useMetricsStore';
import { Cpu, MemoryStick, KeyRound } from 'lucide-react';

export default function Dashboard() {
  const metrics = useMetricsStore((state) => state.metrics);

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-1">
        <h2 className="text-xl font-semibold text-zinc-100">System Overview</h2>
        <p className="text-sm text-zinc-400">Live telemtry from the Bitcask gRPC Engine</p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        {/* CPU Card */}
        <div className="bg-zinc-900 border border-zinc-800 rounded-lg p-5 flex flex-col gap-4 shadow-sm hover:border-zinc-700 transition-colors">
          <div className="flex items-center gap-2 text-zinc-500 uppercase text-xs font-bold tracking-wider">
            <Cpu size={16} className="text-emerald-500" />
            CPU Usage
          </div>
          <div className="flex items-baseline gap-2">
            <span className="text-4xl font-light text-zinc-100">
              {metrics ? metrics.cpuUsagePercent.toFixed(1) : '--'}
            </span>
            <span className="text-zinc-500 font-medium">%</span>
          </div>
        </div>

        {/* RAM Card */}
        <div className="bg-zinc-900 border border-zinc-800 rounded-lg p-5 flex flex-col gap-4 shadow-sm hover:border-zinc-700 transition-colors">
          <div className="flex items-center gap-2 text-zinc-500 uppercase text-xs font-bold tracking-wider">
            <MemoryStick size={16} className="text-emerald-500" />
            Memory (RAM)
          </div>
          <div className="flex items-baseline gap-2">
            <span className="text-4xl font-light text-zinc-100">
              {metrics ? metrics.ramUsageMb.toFixed(0) : '--'}
            </span>
            <span className="text-zinc-500 font-medium">MB</span>
          </div>
        </div>

        {/* Total Keys Card */}
        <div className="bg-zinc-900 border border-zinc-800 rounded-lg p-5 flex flex-col gap-4 shadow-sm hover:border-zinc-700 transition-colors">
          <div className="flex items-center gap-2 text-zinc-500 uppercase text-xs font-bold tracking-wider">
            <KeyRound size={16} className="text-emerald-500" />
            Total Keys
          </div>
          <div className="flex items-baseline gap-2">
            <span className="text-4xl font-light text-emerald-400">
              {metrics ? metrics.totalKeys : '--'}
            </span>
          </div>
        </div>
      </div>

      {/* Activity Chart Placeholder */}
      <div className="mt-8 bg-zinc-900 border border-zinc-800 rounded-lg p-5 h-64 flex flex-col">
        <h3 className="text-zinc-400 text-sm font-medium mb-4">Operations over time</h3>
        <div className="flex-1 border border-zinc-800/50 rounded flex items-center justify-center bg-zinc-950/30">
          <span className="text-zinc-600 text-sm">Chart Data Unavailable</span>
        </div>
      </div>
    </div>
  );
}
