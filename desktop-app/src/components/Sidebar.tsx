import { LayoutDashboard, Database, TerminalSquare, Settings } from 'lucide-react';

interface SidebarProps {
  currentView: 'dashboard' | 'explorer' | 'terminal' | 'settings';
  setCurrentView: (view: 'dashboard' | 'explorer' | 'terminal' | 'settings') => void;
}

export default function Sidebar({ currentView, setCurrentView }: SidebarProps) {
  const menuItems = [
    { id: 'dashboard', label: 'Dashboard', icon: LayoutDashboard },
    { id: 'explorer', label: 'Table Editor', icon: Database },
    { id: 'terminal', label: 'Query Terminal', icon: TerminalSquare },
  ] as const;

  return (
    <aside className="w-64 border-r border-zinc-800 bg-zinc-950 flex flex-col justify-between h-full">
      <div>
        {/* Logo Area */}
        <div className="flex items-center gap-3 px-6 h-16 border-b border-zinc-800">
          <div className="w-6 h-6 bg-emerald-500 rounded-md shadow-[0_0_12px_rgba(16,185,129,0.5)]"></div>
          <span className="text-lg font-semibold tracking-wide text-zinc-100">Bitcask DB</span>
        </div>

        {/* Navigation */}
        <nav className="flex flex-col gap-1 px-3 mt-6">
          {menuItems.map((item) => {
            const isActive = currentView === item.id;
            const Icon = item.icon;
            return (
              <button
                key={item.id}
                onClick={() => setCurrentView(item.id)}
                className={`flex items-center gap-3 px-3 py-2 rounded-md transition-all text-sm font-medium ${
                  isActive
                    ? 'bg-emerald-500/10 text-emerald-500 border-l-2 border-emerald-500'
                    : 'text-zinc-400 hover:bg-zinc-800/50 hover:text-zinc-100 border-l-2 border-transparent'
                }`}
              >
                <Icon size={18} className={isActive ? 'text-emerald-500' : 'text-zinc-500'} />
                {item.label}
              </button>
            );
          })}
        </nav>
      </div>

      {/* Settings at Bottom */}
      <div className="px-3 pb-6">
        <button
          onClick={() => setCurrentView('settings')}
          className={`flex items-center gap-3 px-3 py-2 w-full rounded-md transition-all text-sm font-medium ${
            currentView === 'settings'
              ? 'bg-emerald-500/10 text-emerald-500 border-l-2 border-emerald-500'
              : 'text-zinc-400 hover:bg-zinc-800/50 hover:text-zinc-100 border-l-2 border-transparent'
          }`}
        >
          <Settings size={18} className={currentView === 'settings' ? 'text-emerald-500' : 'text-zinc-500'} />
          Settings
        </button>
      </div>
    </aside>
  );
}
