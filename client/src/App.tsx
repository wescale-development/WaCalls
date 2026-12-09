import { useEffect, useState } from "react";
import { LoginPage } from "@/pages/LoginPage";
import { PlusCircle } from "lucide-react";
import { TooltipProvider } from "@/components/ui/tooltip";
import { Toaster } from "@/components/ui/sonner";
import { AppShell } from "@/components/layout/AppShell";
import { CallsPage } from "@/pages/CallsPage";
import { SessionPairing } from "@/components/domain/session/SessionPairing";
import { SessionHeader } from "@/components/domain/session/SessionHeader";
import { IncomingCallModal } from "@/components/domain/call/IncomingCallModal";
import { EmptyState } from "@/components/shared/EmptyState";
import { ensureSessionsWired, resetSessionsWired, useSessions } from "@/stores/sessions";
import { ensureCallsWired, resetCallsWired } from "@/stores/calls";
import { useTheme } from "@/stores/theme";

export const App = () => {
  const sessions = useSessions((s) => s.sessions);
  const activeId = useSessions((s) => s.activeId);
  const theme = useTheme((s) => s.theme);

  const [authChecked, setAuthChecked] = useState(false);
  const [authenticated, setAuthenticated] = useState(false);

  useEffect(() => {
    let alive = true;
    fetch("/api/auth/status", { credentials: "same-origin" })
      .then((r) => r.json())
      .then((data: { authenticated?: boolean }) => { if (alive) { setAuthenticated(Boolean(data.authenticated)); setAuthChecked(true); } })
      .catch(() => { if (alive) setAuthChecked(true); });
    return () => { alive = false; };
  }, []);

  useEffect(() => {
    if (authenticated) { ensureSessionsWired(); ensureCallsWired(); }
  }, [authenticated]);

  const active = sessions.find((s) => s.id === activeId) ?? null;
  const logout = async () => {
    try { await fetch("/api/auth/logout", { method: "POST", credentials: "same-origin" }); }
    finally { resetCallsWired(); resetSessionsWired(); setAuthenticated(false); }
  };

  return (
    <TooltipProvider delayDuration={200}>
      {!authChecked ? <div className="flex min-h-screen items-center justify-center text-sm text-muted-foreground">Carregando…</div> : !authenticated ? <LoginPage onLogin={() => setAuthenticated(true)} /> : <AppShell onLogout={logout}>
        {sessions.length === 0 ? (
          <EmptyState
            icon={<PlusCircle className="h-6 w-6" />}
            title="No accounts yet"
            description="Create your first WhatsApp account from the sidebar to start calling."
          />
        ) : active ? (
          <div className="space-y-6">
            <SessionHeader session={active} />
            {active.paired ? <CallsPage sid={active.id} /> : <SessionPairing session={active} />}
          </div>
        ) : (
          <EmptyState title="Select an account" description="Choose an account from the sidebar." />
        )}
      </AppShell>}
      {authenticated && <IncomingCallModal />}
      <Toaster theme={theme} position="top-right" richColors closeButton />
    </TooltipProvider>
  );
};
