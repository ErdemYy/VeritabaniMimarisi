import { useState, useRef, useEffect } from 'react';
import { invoke } from '@tauri-apps/api/core';

interface TerminalOutput {
  command: string;
  result: string;
  isError: boolean;
}

export default function Terminal() {
  const [history, setHistory] = useState<TerminalOutput[]>([]);
  const [input, setInput] = useState('');
  const endRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    endRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [history]);

  const handleCommand = async (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.key !== 'Enter' || !input.trim()) return;

    const cmdString = input.trim();
    setInput('');
    
    // Parse input
    const parts = cmdString.split(' ');
    const command = parts[0].toUpperCase();
    const args = parts.slice(1);

    let result = '';
    let isError = false;

    try {
      switch (command) {
        case 'GET':
          if (args.length !== 1) throw new Error("Usage: GET <key>");
          result = await invoke('db_get', { key: args[0] });
          break;
        case 'SET':
          if (args.length < 2) throw new Error("Usage: SET <key> <value>");
          result = await invoke('db_put', { key: args[0], value: args.slice(1).join(' ') });
          result = "OK";
          break;
        case 'DEL':
          if (args.length !== 1) throw new Error("Usage: DEL <key>");
          await invoke('db_delete', { key: args[0] });
          result = "OK";
          break;
        case 'SCAN':
          const prefix = args[0] || '';
          const pairs: {key: string, value: string}[] = await invoke('db_scan', { prefix });
          if (pairs.length === 0) {
            result = "(empty list)";
          } else {
            result = pairs.map(p => `${p.key} = ${p.value}`).join('\n');
          }
          break;
        case 'CLEAR':
          setHistory([]);
          return;
        default:
          throw new Error(`ERR unknown command '${command}'`);
      }
    } catch (err: any) {
      result = err.toString();
      isError = true;
    }

    setHistory(prev => [...prev, { command: cmdString, result, isError }]);
  };

  return (
    <div className="flex flex-col h-full bg-zinc-950 rounded-xl border border-zinc-800 p-4 font-mono shadow-2xl animate-in fade-in duration-500 relative">
      {/* Mac-like Window Controls */}
      <div className="flex items-center gap-2 mb-4 pb-4 border-b border-zinc-900">
        <div className="w-3 h-3 rounded-full bg-red-500/80"></div>
        <div className="w-3 h-3 rounded-full bg-yellow-500/80"></div>
        <div className="w-3 h-3 rounded-full bg-green-500/80"></div>
        <span className="ml-2 text-xs text-zinc-600 font-sans tracking-widest uppercase font-semibold">Bitcask CLI</span>
      </div>
      
      <div className="flex-1 overflow-y-auto mb-4 space-y-4 text-sm pb-10">
        <div className="text-zinc-500">
          Bitcask DB Query Terminal v1.0.0<br/>
          Commands: GET &lt;key&gt;, SET &lt;key&gt; &lt;value&gt;, DEL &lt;key&gt;, SCAN [prefix], CLEAR
        </div>
        
        {history.map((h, i) => (
          <div key={i} className="space-y-1">
            <div className="flex gap-2 text-zinc-300">
              <span className="text-emerald-500">❯</span>
              <span>{h.command}</span>
            </div>
            <div className={`whitespace-pre-wrap pl-4 ${h.isError ? 'text-red-400' : 'text-blue-300'}`}>
              {h.result}
            </div>
          </div>
        ))}
        <div ref={endRef} />
      </div>

      <div className="absolute bottom-4 left-4 right-4 flex items-center gap-3 text-zinc-300 bg-zinc-900/80 p-3 rounded-lg border border-zinc-800 focus-within:border-emerald-500/50 backdrop-blur transition-colors">
        <span className="text-emerald-500 font-bold">❯</span>
        <input 
          type="text" 
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyDown={handleCommand}
          className="bg-transparent flex-1 focus:outline-none placeholder-zinc-700"
          placeholder="Type a command... (e.g. SET config:theme dark)"
          spellCheck={false}
          autoComplete="off"
        />
      </div>
    </div>
  );
}
