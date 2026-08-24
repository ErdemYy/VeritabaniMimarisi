import { useEffect, useState } from 'react';
import { useMetricsStore } from './store/useMetricsStore';
import Layout from './components/Layout';
import Dashboard from './components/Dashboard';
import TableEditor from './components/TableEditor';
import Terminal from './components/Terminal';

type View = 'dashboard' | 'explorer' | 'terminal' | 'settings';

export default function App() {
  const startListening = useMetricsStore((state) => state.startListening);
  const [currentView, setCurrentView] = useState<View>('dashboard');

  useEffect(() => {
    startListening();
  }, [startListening]);

  const renderContent = () => {
    switch (currentView) {
      case 'dashboard':
        return <Dashboard />;
      case 'explorer':
        return <TableEditor />;
      case 'terminal':
        return <Terminal />;
      case 'settings':
        return (
          <div className="flex items-center justify-center h-full text-zinc-500 font-medium animate-in fade-in">
            Settings Integration (Pending)
          </div>
        );
      default:
        return null;
    }
  };

  const getPageTitle = () => {
    switch (currentView) {
      case 'dashboard': return 'Dashboard';
      case 'explorer': return 'Table Editor';
      case 'terminal': return 'Query Terminal';
      case 'settings': return 'Settings';
      default: return 'Overview';
    }
  };

  return (
    <Layout 
      currentView={currentView} 
      setCurrentView={setCurrentView}
      pageTitle={getPageTitle()}
    >
      {renderContent()}
    </Layout>
  );
}
