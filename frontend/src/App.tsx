import { BrowserRouter, Navigate, Route, Routes } from "react-router-dom";
import { AuthProvider } from "./context/AuthContext";
import { StripeCatalogProvider } from "./context/StripeCatalogContext";
import { AuthenticatedLayout } from "./components/AuthenticatedLayout";
import { GuestOnly } from "./components/RedirectIfAuthenticated";
import { MarketingLayout } from "./components/MarketingLayout";
import { RedirectIfAuthenticated } from "./components/RedirectIfAuthenticated";
import { RequireAuth } from "./components/RequireAuth";
import { RequireSubscription } from "./components/RequireSubscription";
import { DashboardPage } from "./pages/DashboardPage";
import { LandingPage } from "./pages/LandingPage";
import { LoginPage } from "./pages/LoginPage";
import { PrivacyPolicyPage } from "./pages/PrivacyPolicyPage";
import { ProfilePage } from "./pages/ProfilePage";
import { SubscriptionPage } from "./pages/SubscriptionPage";
import { TermsOfUsePage } from "./pages/TermsOfUsePage";

export default function App() {
  return (
    <BrowserRouter>
      <AuthProvider>
        <StripeCatalogProvider>
          <Routes>
            <Route element={<MarketingLayout />}>
              <Route
                path="/"
                element={
                  <RedirectIfAuthenticated>
                    <LandingPage />
                  </RedirectIfAuthenticated>
                }
              />
              <Route path="/privacy-policy" element={<PrivacyPolicyPage />} />
              <Route path="/terms-of-use" element={<TermsOfUsePage />} />
            </Route>
            <Route
              path="/login"
              element={
                <GuestOnly>
                  <LoginPage />
                </GuestOnly>
              }
            />
            <Route
              element={
                <RequireAuth>
                  <AuthenticatedLayout />
                </RequireAuth>
              }
            >
              <Route path="/profile" element={<ProfilePage />} />
              <Route path="/subscription" element={<SubscriptionPage />} />
              <Route
                path="/dashboard"
                element={
                  <RequireSubscription>
                    <DashboardPage />
                  </RequireSubscription>
                }
              />
            </Route>
            <Route path="*" element={<Navigate to="/" replace />} />
          </Routes>
        </StripeCatalogProvider>
      </AuthProvider>
    </BrowserRouter>
  );
}
