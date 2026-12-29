import { useEffect, useState } from "react";
import { HistoryOutlined } from "@ant-design/icons";
import { Button, Descriptions, Skeleton } from "antd";
import dayjs from "dayjs";
import { Link } from "react-router-dom";
import { useAuth } from "@/contexts/AuthContext";
import { userService } from "@/services/users/user-service";
import type { UserName } from "@/types/user";
import { auditRecordPath, type RecordEntityType } from "@/utils/audit";

interface RecordInfoProps {
  entityType: RecordEntityType;
  entityId: number;
  createdAt: string;
  createdById?: number;
  updatedAt: string;
  /** Ausente enquanto o registro nunca foi alterado. */
  updatedById?: number;
}

const formatDate = (iso: string) => dayjs(iso).format("DD/MM/YYYY [às] HH:mm");

// Bloco "Registro" dos detalhes de um cadastro: quem cadastrou, quem fez a última alteração e o atalho
// para o histórico na Auditoria.
export function RecordInfo({ entityType, entityId, createdAt, createdById, updatedAt, updatedById }: RecordInfoProps) {
  const { hasPermission } = useAuth();
  // undefined = carregando; null = a consulta falhou (o bloco mostra só as datas).
  const [names, setNames] = useState<UserName[] | null | undefined>(undefined);

  useEffect(() => {
    const ids = [...new Set([createdById, updatedById].filter((id): id is number => !!id))];
    if (ids.length === 0) {
      setNames([]);
      return;
    }
    let cancelled = false;
    setNames(undefined);
    userService
      .names(ids)
      .then((result) => {
        if (!cancelled) setNames(result);
      })
      .catch(() => {
        if (!cancelled) setNames(null);
      });
    return () => {
      cancelled = true;
    };
  }, [createdById, updatedById]);

  const describe = (userId: number | undefined, date: string) => {
    if (names === undefined) return <Skeleton.Input active size="small" />;
    if (names === null) return formatDate(date);
    const user = names.find((item) => item.id === userId);
    const name = user ? `${user.name}${user.deleted ? " (excluído)" : ""}` : "Usuário não identificado";
    return `${name}, em ${formatDate(date)}`;
  };

  return (
    <div style={{ marginTop: 20, overflowWrap: "anywhere" }}>
      <div style={{ fontSize: 13, fontWeight: 600, marginBottom: 10 }}>Registro</div>
      <Descriptions column={1} size="small" bordered>
        <Descriptions.Item label="Cadastrado por">{describe(createdById, createdAt)}</Descriptions.Item>
        <Descriptions.Item label="Alterado por">
          {updatedById ? describe(updatedById, updatedAt) : "Nenhuma alteração"}
        </Descriptions.Item>
      </Descriptions>
      {hasPermission("audit.view") && (
        <Link to={auditRecordPath(entityType, entityId)}>
          <Button type="link" icon={<HistoryOutlined />} style={{ paddingInline: 0, marginTop: 4 }}>
            Ver histórico
          </Button>
        </Link>
      )}
    </div>
  );
}
