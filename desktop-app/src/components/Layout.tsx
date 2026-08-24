import React from 'react';
import Sidebar from './Sidebar';

interface LayoutProps {
  children: React.ReactNode;
  currentView: 'dashboard' | 'explorer' | 'terminal' | 'settings';
  setCurrentView: (view: 'dashboard' | 'explorer' | 'terminal' | 'settings') => void;
  pageTitle: string;
}

export default function Layout({ children, currentView, setCurrentView, pageTitle }: LayoutProps) {
  return (
    <div className="flex h-screen w-full bg-zinc-950 text-zinc-100 font-sans overflow-hidden selection:bg-emerald-500/30">
      <Sidebar currentView={currentView} setCurrentView={setCurrentView} />

      <div className="flex-1 flex flex-col h-full overflow-hidden bg-[#1c1c1c]">
        {/* Top Header */}
        <header className="h-16 border-b border-zinc-800 bg-zinc-950/50 flex items-center justify-between px-8 shrink-0">
          <h1 className="text-xl font-semibold text-zinc-100">{pageTitle}</h1>
          
          <div className="flex items-center gap-2 px-3 py-1.5 rounded-full border border-zinc-800 bg-zinc-900/50 text-xs font-medium text-zinc-300">
            <span className="w-2 h-2 rounded-full bg-emerald-500 animate-pulse"></span>
            Connected to 127.0.0.1:50051
          </div>
        </header>

        {/* Main Content Area */}
        <main className="flex-1 overflow-y-auto p-8">
          <div className="max-w-6xl mx-auto h-full">
            {children}
          </div>
        </main>
      </div>
    </div>
  );
}
