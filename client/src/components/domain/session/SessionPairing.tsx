import { useState } from "react";
import { Loader2, Phone } from "lucide-react";
import { QRCodeSVG } from "qrcode.react";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
import { toast } from "sonner";
import { useSessions } from "@/stores/sessions";
import type { SessionInfo } from "@/types/session";

export const SessionPairing = ({ session }: { session: SessionInfo }) => {
  const qr = useSessions((s) => s.qrs[session.id]);
  const [phone, setPhone] = useState("");
  const [pairCode, setPairCode] = useState("");
  const [loadingCode, setLoadingCode] = useState(false);

  const requestCode = async () => {
    const digits = phone.replace(/\D/g, "");
    if (digits.length < 10 || digits.length > 15) { toast.error("Informe o telefone com DDI e DDD."); return; }
    setLoadingCode(true);
    setPairCode("");
    try {
      const response = await fetch(`/api/sessions/${session.id}/pair-code`, { method: "POST", headers: { "Content-Type": "application/json" }, credentials: "same-origin", body: JSON.stringify({ phone: digits }) });
      const data = await response.json();
      if (!response.ok) throw new Error(data.error || "Não foi possível gerar o código.");
      setPairCode(data.code);
    } catch (error) { toast.error(error instanceof Error ? error.message : "Falha ao gerar código."); }
    finally { setLoadingCode(false); }
  };

  return (
    <div className="flex min-h-[55vh] items-center justify-center">
      <Card className="w-full max-w-md">
        <CardHeader className="items-center text-center">
          <CardTitle>Conectar {session.name}</CardTitle>
          <CardDescription>
            Abra o WhatsApp → Aparelhos conectados → Conectar aparelho e escaneie o QR Code.
          </CardDescription>
        </CardHeader>
        <CardContent className="flex flex-col items-center gap-4">
          <div className="w-full space-y-2 rounded-lg border p-3">\n            <div className="flex items-center gap-2 text-sm font-medium"><Phone className="h-4 w-4" /> Parear por número de telefone</div>\n            <Input value={phone} onChange={(e) => setPhone(e.target.value)} placeholder="5511999999999 (DDI + DDD + número)" inputMode="numeric" />\n            <Button className="w-full" variant="outline" onClick={requestCode} disabled={loadingCode || !phone.trim()}>{loadingCode ? <Loader2 className="h-4 w-4 animate-spin" /> : <Phone className="h-4 w-4" />} Gerar código de pareamento</Button>\n            {pairCode && <div className="rounded-md bg-muted p-3 text-center"><p className="mb-1 text-xs text-muted-foreground">Digite este código no WhatsApp do celular</p><p className="font-mono text-2xl font-bold tracking-[0.2em]">{pairCode}</p></div>}\n            <p className="text-xs text-muted-foreground">No celular: WhatsApp → Aparelhos conectados → Conectar aparelho → Conectar com número de telefone.</p>\n          </div>\n          <div className="flex w-full items-center gap-2 text-xs text-muted-foreground"><span className="h-px flex-1 bg-border" />OU QR CODE<span className="h-px flex-1 bg-border" /></div>\n          {qr ? (
            <div className="rounded-lg border bg-white p-3">
              <QRCodeSVG value={qr} size={210} marginSize={1} />
            </div>
          ) : session.state === "logged_out" ? (
            <Badge variant="destructive">Desconectado — use Reativar para gerar um novo QR Code</Badge>
          ) : (
            <>
              <Skeleton className="h-[232px] w-[232px] rounded-lg" />
              <Badge variant="muted" className="gap-1.5">
                <Loader2 className="h-3 w-3 animate-spin" /> Aguardando QR Code…
              </Badge>
            </>
          )}
        </CardContent>
      </Card>
    </div>
  );
};
