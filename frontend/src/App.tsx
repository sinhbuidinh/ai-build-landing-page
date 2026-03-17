import { AppProvider, Frame, Navigation, TopBar } from '@shopify/polaris';
import enTranslations from '@shopify/polaris/locales/en.json';
import '@shopify/polaris/build/esm/styles.css';
import { BrowserRouter, Route, Routes, useNavigate, useLocation } from 'react-router-dom';
import { HomeIcon, PlusCircleIcon } from '@shopify/polaris-icons';
import { useState, useCallback } from 'react';
import DashboardPage from './pages/DashboardPage';
import BuilderPage from './pages/BuilderPage';
import EditorPage from './pages/EditorPage';

function AppShell() {
  const navigate = useNavigate();
  const location = useLocation();
  const [mobileNavOpen, setMobileNavOpen] = useState(false);

  const toggleMobileNav = useCallback(() => setMobileNavOpen((v) => !v), []);

  const topBar = (
    <TopBar
      showNavigationToggle
      onNavigationToggle={toggleMobileNav}
    />
  );

  const nav = (
    <Navigation location={location.pathname}>
      <Navigation.Section
        items={[
          {
            label: 'Dashboard',
            icon: HomeIcon,
            url: '/',
            onClick: () => navigate('/'),
            selected: location.pathname === '/',
          },
          {
            label: 'New Page',
            icon: PlusCircleIcon,
            url: '/builder',
            onClick: () => navigate('/builder'),
            selected: location.pathname === '/builder',
          },
        ]}
      />
    </Navigation>
  );

  return (
    <Frame
      topBar={topBar}
      navigation={nav}
      showMobileNavigation={mobileNavOpen}
      onNavigationDismiss={toggleMobileNav}
    >
      <Routes>
        <Route path="/" element={<DashboardPage />} />
        <Route path="/builder" element={<BuilderPage />} />
        <Route path="/editor/:id" element={<EditorPage />} />
      </Routes>
    </Frame>
  );
}

export default function App() {
  return (
    <AppProvider i18n={enTranslations}>
      <BrowserRouter>
        <AppShell />
      </BrowserRouter>
    </AppProvider>
  );
}
