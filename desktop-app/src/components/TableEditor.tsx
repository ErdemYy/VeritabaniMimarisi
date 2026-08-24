import { useState, useEffect } from 'react';
import { invoke } from '@tauri-apps/api/core';
import { Plus, RefreshCw, Pencil, Trash2 } from 'lucide-react';

interface KeyValue {
  key: string;
  value: string;
}

export default function TableEditor() {
  const [data, setData] = useState<KeyValue[]>([]);
  const [loading, setLoading] = useState(false);

  const fetchKeys = async () => {
    setLoading(true);
    try {
      const result: KeyValue[] = await invoke('db_scan', { prefix: '' });
      setData(result || []);
    } catch (e) {
      console.error(e);
    }
    setLoading(false);
  };

  useEffect(() => {
    fetchKeys();
  }, []);

  return (
    <div className="flex flex-col h-full bg-zinc-900 border border-zinc-800 rounded-lg shadow-sm">
      
      {/* Table Toolbar */}
      <div className="flex items-center justify-between p-4 border-b border-zinc-800 bg-zinc-900/50 rounded-t-lg">
        <div className="flex items-center gap-2">
          <h2 className="text-sm font-medium text-zinc-100">Bitcask Engine Records</h2>
          <span className="px-2 py-0.5 rounded-full bg-zinc-800 text-xs text-zinc-400 border border-zinc-700">
            {data.length} keys
          </span>
        </div>
        <div className="flex gap-2">
          <button 
            onClick={fetchKeys} 
            className="p-2 text-zinc-400 hover:text-zinc-100 hover:bg-zinc-800 rounded-md transition-colors"
            title="Refresh"
          >
            <RefreshCw size={16} className={loading ? "animate-spin" : ""} />
          </button>
          <button className="flex items-center gap-2 px-3 py-1.5 bg-emerald-500 hover:bg-emerald-600 text-white text-sm font-medium rounded-md transition-colors shadow-sm">
            <Plus size={16} />
            Insert Row
          </button>
        </div>
      </div>

      {/* Table Grid */}
      <div className="flex-1 overflow-auto">
        <table className="w-full text-left border-collapse">
          <thead className="sticky top-0 bg-zinc-900 border-b border-zinc-800 shadow-sm z-10">
            <tr>
              <th className="px-4 py-3 text-xs font-semibold text-zinc-400 uppercase tracking-wider w-1/3">Key (string)</th>
              <th className="px-4 py-3 text-xs font-semibold text-zinc-400 uppercase tracking-wider w-1/2">Value (bytes)</th>
              <th className="px-4 py-3 text-xs font-semibold text-zinc-400 uppercase tracking-wider text-right">Actions</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-zinc-800/50">
            {data.length === 0 ? (
              <tr>
                <td colSpan={3} className="px-4 py-12 text-center text-zinc-500 text-sm">
                  No records found. Try inserting a row.
                </td>
              </tr>
            ) : (
              data.map((row) => (
                <tr key={row.key} className="hover:bg-zinc-800/50 transition-colors group">
                  <td className="px-4 py-3 text-sm font-mono text-emerald-400 whitespace-nowrap">{row.key}</td>
                  <td className="px-4 py-3 text-sm text-zinc-300 font-mono truncate max-w-xs">{row.value}</td>
                  <td className="px-4 py-3 text-right">
                    <div className="flex justify-end gap-2 opacity-0 group-hover:opacity-100 transition-opacity">
                      <button className="p-1.5 text-zinc-500 hover:text-zinc-100 hover:bg-zinc-700 rounded-md transition-colors">
                        <Pencil size={14} />
                      </button>
                      <button className="p-1.5 text-zinc-500 hover:text-red-400 hover:bg-zinc-700 rounded-md transition-colors">
                        <Trash2 size={14} />
                      </button>
                    </div>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
