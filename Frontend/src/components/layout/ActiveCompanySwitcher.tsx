import { useState } from "react";
import { AppIcon } from "@/components/common/AppIcon";
import { Drawer, List, Typography } from "antd";
import { useAuth } from "@/contexts/AuthContext";
import { useFeedback } from "@/hooks/useFeedback";
import { getApiErrorMessage } from "@/utils/api-error";
import { companyLogoUrl } from "@/services/companies/company-service";

const { Text } = Typography;

interface ActiveCompanySwitcherProps {
  /** Menu lateral recolhido: mostra só o ícone/logo da empresa. */
  collapsed: boolean;
}

// Mostra a Company ativa no pé do menu lateral (a marca Lumini Hub fica no topo, ver AppSider.tsx;
// o nome da empresa também aparece, só de leitura, na barra de status). Usa a logo real da
// empresa (Company.LogoFile, CFG-7) quando ela tem uma cadastrada — via
// has_logo em visible_companies (CFG-6.2.1) — e cai pro ícone genérico
// ph:buildings quando não tem. A logo é renderizada sem nenhum card/fundo
// por trás (decisão do usuário, ver plano_empresa.md § "Logo da empresa
// ativa em runtime no sidebar") — solta sobre o fundo normal do sidebar.
//
// Os dados (active_company_name/visible_companies) vêm embutidos em
// ApiUserDetail (login/refresh/me), NÃO de GET /companies — de propósito:
// esse endpoint exige companies.view, uma permission de administração do
// cadastro que a maioria dos perfis operacionais (Financeiro, Vendas etc.)
// nunca tem. Saber em qual empresa você está e trocar entre as que você
// enxerga é identidade de sessão, não administração — não pode depender
// dessa permission (achado testando com a Maria/perfil Financeiro).
//
// Só quem enxerga mais de uma Company (master, ou com
// companies.hierarchy.view) pode clicar pra trocar; pra quem só tem uma,
// fica só informativo, sem o destaque de "clicável".
export function ActiveCompanySwitcher({ collapsed }: ActiveCompanySwitcherProps) {
  const { user, setActiveCompany } = useAuth();
  const feedback = useFeedback();

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [switching, setSwitching] = useState<number | null>(null);

  const companies = user?.visible_companies ?? [];
  const canSwitch = companies.length > 1;
  const activeCompany = companies.find((c) => c.id === user?.active_company_id);

  const handleSelect = async (companyId: number) => {
    if (companyId === user?.active_company_id) {
      setDrawerOpen(false);
      return;
    }
    setSwitching(companyId);
    try {
      await setActiveCompany(companyId);
      feedback.success("Empresa ativa alterada com sucesso.");
      setDrawerOpen(false);
    } catch (error) {
      feedback.error(getApiErrorMessage(error, "Erro ao trocar de empresa."));
    } finally {
      setSwitching(null);
    }
  };

  return (
    <>
      <div
        onClick={canSwitch ? () => setDrawerOpen(true) : undefined}
        // Só vira botão (foco pelo teclado, leitor de tela) quando há mais de uma empresa para trocar.
        role={canSwitch ? "button" : undefined}
        tabIndex={canSwitch ? 0 : undefined}
        aria-label={canSwitch ? `Trocar de empresa (atual: ${user?.active_company_name ?? "nenhuma"})` : undefined}
        onKeyDown={
          canSwitch
            ? (event) => {
                if (event.key === "Enter" || event.key === " ") {
                  event.preventDefault();
                  setDrawerOpen(true);
                }
              }
            : undefined
        }
        style={{
          display: "flex",
          alignItems: "center",
          justifyContent: collapsed ? "center" : "flex-start",
          gap: 10,
          minWidth: 0,
          padding: collapsed ? "16px 0" : "16px 16px",
          cursor: canSwitch ? "pointer" : "default",
        }}
      >
        {activeCompany?.has_logo ? (
          <img
            src={companyLogoUrl(activeCompany.id)}
            alt=""
            style={{ width: 22, height: 22, objectFit: "contain", flexShrink: 0 }}
          />
        ) : (
          <AppIcon name="ph:buildings" width={22} height={22} style={{ flexShrink: 0, opacity: 0.85 }} />
        )}
        {!collapsed && (
          <>
            <span
              style={{
                fontSize: 14,
                fontWeight: 600,
                whiteSpace: "nowrap",
                overflow: "hidden",
                textOverflow: "ellipsis",
              }}
            >
              {user?.active_company_name || "—"}
            </span>
            {canSwitch && (
              <AppIcon
                name="ph:swap"
                width={16}
                height={16}
                style={{ flexShrink: 0, opacity: 0.6 }}
              />
            )}
          </>
        )}
      </div>

      <Drawer
        title="Trocar de Empresa"
        open={drawerOpen}
        onClose={() => setDrawerOpen(false)}
        width={360}
      >
        <List
          dataSource={companies}
          renderItem={(company) => (
            <List.Item
              onClick={() => void handleSelect(company.id)}
              style={{
                cursor: "pointer",
                borderRadius: 8,
                paddingLeft: 12,
                paddingRight: 12,
                background:
                  company.id === user?.active_company_id ? "rgba(0,0,0,0.04)" : undefined,
              }}
            >
              <List.Item.Meta
                avatar={
                  company.has_logo ? (
                    <img
                      src={companyLogoUrl(company.id)}
                      alt=""
                      style={{ width: 20, height: 20, objectFit: "contain" }}
                    />
                  ) : (
                    <AppIcon name="ph:buildings" width={20} height={20} />
                  )
                }
                title={company.name}
              />
              {switching === company.id && <Text type="secondary">Trocando...</Text>}
              {company.id === user?.active_company_id && (
                <AppIcon name="ph:check-circle-fill" width={18} height={18} color="#52c41a" />
              )}
            </List.Item>
          )}
        />
      </Drawer>
    </>
  );
}
