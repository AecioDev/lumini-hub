import type { Key, ReactNode } from "react";
import { MenuOutlined } from "@ant-design/icons";
import {
  App,
  Button,
  Card,
  Dropdown,
  Empty,
  Pagination,
  Popconfirm,
  Skeleton,
  Space,
  Spin,
  Table,
  Tooltip,
  theme,
  type MenuProps,
  type TableProps,
} from "antd";
import { Link } from "react-router-dom";
import { BREAKPOINT_TABLET } from "@/components/layout/layout-constants";
import { useActionButtonSize } from "@/hooks/useActionButtonSize";
import { useMediaQuery } from "@/hooks/useMediaQuery";

// Uma ação sobre a linha (ver, editar, excluir). A tela a descreve uma vez só, com as permissões já
// aplicadas, e ela vira botão na coluna "Ações" da tabela (RowActionButtons) e item do menu do cartão.
export interface RowAction {
  key: string;
  label: string;
  icon: ReactNode;
  danger?: boolean;
  /** Rota para onde a ação leva (ex.: a tela de edição). */
  to?: string;
  onClick?: () => void;
  /**
   * Pede confirmação antes (Popconfirm na tabela, caixa de confirmação no cartão). Por padrão é uma ação
   * destrutiva: botão vermelho "Excluir". Numa ação que não exclui, informe `okText` e `danger: false`.
   */
  confirm?: {
    title: string;
    description: string;
    onConfirm: () => void | Promise<void>;
    okText?: string;
    danger?: boolean;
  };
}

// Botões de ícone da coluna "Ações" da tabela.
export function RowActionButtons({ actions }: { actions: RowAction[] }) {
  const size = useActionButtonSize();
  return (
    <Space size={6}>
      {actions.map((action) => {
        const button = (
          <Button
            size={size}
            danger={action.danger}
            icon={action.icon}
            aria-label={action.label}
            onClick={action.to ? undefined : action.onClick}
          />
        );
        if (action.confirm) {
          return (
            // O tooltip envolve o Popconfirm: a ação com confirmação também mostra o seu nome ao passar o mouse.
            <Tooltip key={action.key} title={action.label}>
              <Popconfirm
                title={action.confirm.title}
                description={action.confirm.description}
                okText={action.confirm.okText ?? "Excluir"}
                okButtonProps={{ danger: action.confirm.danger ?? true }}
                cancelText="Cancelar"
                onConfirm={action.confirm.onConfirm}
              >
                {button}
              </Popconfirm>
            </Tooltip>
          );
        }
        const withLink = action.to ? <Link to={action.to}>{button}</Link> : button;
        return (
          <Tooltip key={action.key} title={action.label}>
            {withLink}
          </Tooltip>
        );
      })}
    </Space>
  );
}

// Como uma linha da lista vira um cartão no celular. Cada tela descreve o seu; o resto (tabela, dados,
// paginação, carregamento) é o mesmo.
export interface CardLayout<T> {
  /** Destaque do cartão (ex.: o nome, com avatar). */
  title: (row: T) => ReactNode;
  /** Linha mais fraca logo abaixo do título (ex.: e-mail). */
  subtitle?: (row: T) => ReactNode;
  /** Etiquetas (perfil, status...): o que na tabela fica escondido até rolar para o lado. */
  tags?: (row: T) => ReactNode;
  /** Dados extras em "rótulo: valor"; valor vazio não aparece. */
  fields?: { label: string; value: (row: T) => ReactNode }[];
  /** Ações da linha: as mesmas da coluna "Ações" da tabela, num menu no canto do cartão. */
  actions?: (row: T) => RowAction[];
}

interface ResponsiveTableProps<T> extends TableProps<T> {
  /** Como a linha vira cartão no celular. */
  card: CardLayout<T>;
  /** Dados do celular, quando diferem dos da tabela (ex.: a árvore de empresas vira lista plana). */
  cardDataSource?: T[];
  /** Total de registros mostrado no pé; sem ele vale o `pagination.total` ou a quantidade de linhas. */
  total?: number;
  /** A linha da tabela tem duas linhas de texto (ex.: nome e e-mail): o skeleton usa a mesma altura. */
  twoLineRows?: boolean;
}

const totalLabel = (total: number) => `${total} ${total === 1 ? "registro" : "registros"}`;

// Linhas do skeleton quando a lista não tem paginação (com paginação, vale o tamanho da página).
const SKELETON_ROWS = 5;

// Uma barra do skeleton, com a altura da linha de texto que ela representa.
function SkeletonLine({ width, height }: { width: number | string; height: number }) {
  return (
    <div style={{ height, display: "flex", alignItems: "center" }}>
      <Skeleton active title={{ width, style: { margin: 0, height: 12 } }} paragraph={false} />
    </div>
  );
}

// Primeira carga da tabela: as mesmas colunas, com barras no lugar dos dados.
function TableSkeleton<T extends object>({
  columns = [],
  scroll,
  rows,
  hasPagination,
  twoLineRows,
}: Pick<TableProps<T>, "columns" | "scroll"> & {
  rows: number;
  hasPagination: boolean;
  twoLineRows: boolean;
}) {
  return (
    <div aria-busy="true">
      <Table<{ key: number }>
        scroll={scroll}
        pagination={false}
        dataSource={Array.from({ length: rows }, (_, key) => ({ key }))}
        columns={columns.map((column, index) => ({
          key: index,
          title: column.title as ReactNode,
          width: column.width,
          fixed: column.fixed,
          render: () => <SkeletonLine width="80%" height={twoLineRows ? 40 : 24} />,
        }))}
      />
      {/* Mesma altura do pé da tabela: a paginação do antd (32 px) ou só a linha do total. */}
      <div style={{ margin: hasPagination ? "16px 0" : "12px 0 0" }}>
        <SkeletonLine width={90} height={hasPagination ? 32 : 22} />
      </div>
    </div>
  );
}

// Primeira carga no celular: cartões com as mesmas partes que a tela descreve em `card`.
function CardsSkeleton<T>({ card, rows }: { card: CardLayout<T>; rows: number }) {
  const { token } = theme.useToken();
  const actionSize = useActionButtonSize();
  return (
    <div aria-busy="true">
      <div style={{ display: "flex", flexDirection: "column", gap: 12 }}>
        {Array.from({ length: rows }, (_, index) => (
          <Card key={index} size="small" style={{ background: token.colorFillQuaternary }}>
            <div style={{ display: "flex", alignItems: "flex-start", gap: 8 }}>
              <div style={{ flex: 1, minWidth: 0 }}>
                <SkeletonLine width="60%" height={22} />
              </div>
              {card.actions && <Skeleton.Button active size={actionSize} shape="square" />}
            </div>
            {card.subtitle && <SkeletonLine width="80%" height={19} />}
            {card.tags && (
              <div style={{ marginTop: 8 }}>
                <SkeletonLine width="40%" height={22} />
              </div>
            )}
            {card.fields && (
              <div style={{ marginTop: 8 }}>
                {card.fields.map((field) => (
                  <SkeletonLine key={field.label} width="70%" height={19} />
                ))}
              </div>
            )}
          </Card>
        ))}
      </div>
      <div style={{ marginTop: 16 }}>
        <SkeletonLine width={90} height={24} />
      </div>
    </div>
  );
}

// Lista de cadastro: tabela do antd a partir do tablet e cartões no celular (abaixo de BREAKPOINT_TABLET).
// Toda tela de lista usa este componente, para os módulos novos já nascerem com a versão de celular.
export function ResponsiveTable<T extends object>({
  card,
  cardDataSource,
  total,
  twoLineRows = false,
  ...tableProps
}: ResponsiveTableProps<T>) {
  const isPhone = !useMediaQuery(`(min-width: ${BREAKPOINT_TABLET}px)`);
  const { token } = theme.useToken();
  const { modal } = App.useApp();
  const actionSize = useActionButtonSize();

  const menuFor = (actions: RowAction[]): MenuProps => ({
    items: actions.map((action) => ({
      key: action.key,
      label: action.to ? <Link to={action.to}>{action.label}</Link> : action.label,
      icon: action.icon,
      danger: action.danger,
      onClick: () => {
        if (action.confirm) {
          const { title, description, onConfirm, okText, danger } = action.confirm;
          modal.confirm({
            title,
            content: description,
            okText: okText ?? "Excluir",
            okButtonProps: { danger: danger ?? true },
            cancelText: "Cancelar",
            onOk: onConfirm,
          });
        } else {
          action.onClick?.();
        }
      },
    })),
  });

  const pagination = tableProps.pagination === false ? undefined : tableProps.pagination;
  const rows = (cardDataSource ?? tableProps.dataSource ?? []) as T[];
  const totalCount = total ?? pagination?.total ?? rows.length;
  const totalText = (
    <span style={{ color: token.colorTextSecondary, fontSize: 13 }}>{totalLabel(totalCount)}</span>
  );

  // Carregando sem nada para mostrar: skeleton no lugar de "Não há dados" e do total zerado. Com dados na
  // tela (busca, filtro, troca de página, recarga), eles continuam, com o indicador de carregamento por cima.
  if (tableProps.loading && rows.length === 0) {
    const skeletonRows = pagination?.pageSize ?? SKELETON_ROWS;
    return isPhone ? (
      <CardsSkeleton card={card} rows={skeletonRows} />
    ) : (
      <TableSkeleton<T>
        columns={tableProps.columns}
        scroll={tableProps.scroll}
        rows={skeletonRows}
        hasPagination={Boolean(pagination)}
        twoLineRows={twoLineRows}
      />
    );
  }

  if (!isPhone) {
    // Com paginação o total vai à esquerda dela (showTotal); sem paginação, numa linha abaixo da tabela.
    return (
      <>
        <Table<T>
          {...tableProps}
          pagination={
            pagination ? { ...pagination, showTotal: () => totalText } : tableProps.pagination
          }
        />
        {!pagination && <div style={{ marginTop: 12 }}>{totalText}</div>}
      </>
    );
  }

  const rowKey = tableProps.rowKey;
  const keyOf = (row: T, index: number): Key => {
    if (typeof rowKey === "function") return rowKey(row);
    if (typeof rowKey === "string") return (row as Record<string, Key>)[rowKey];
    return index;
  };

  return (
    <Spin spinning={Boolean(tableProps.loading)}>
      {rows.length === 0 ? (
        <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} />
      ) : (
        <div style={{ display: "flex", flexDirection: "column", gap: 12 }}>
          {rows.map((row, index) => {
            const fields = (card.fields ?? []).filter((f) => {
              const value = f.value(row);
              return value !== null && value !== undefined && value !== "";
            });
            const actions = card.actions?.(row) ?? [];
            return (
              <Card
                key={keyOf(row, index)}
                size="small"
                style={{ background: token.colorFillQuaternary }}
              >
                <div style={{ display: "flex", alignItems: "flex-start", gap: 8 }}>
                  <div style={{ fontWeight: 500, flex: 1, minWidth: 0 }}>{card.title(row)}</div>
                  {actions.length > 0 && (
                    <Dropdown menu={menuFor(actions)} trigger={["click"]} placement="bottomRight">
                      <Button
                        type="text"
                        size={actionSize}
                        icon={<MenuOutlined />}
                        aria-label="Opções"
                      />
                    </Dropdown>
                  )}
                </div>
                {card.subtitle && (
                  <div style={{ fontSize: 12, color: token.colorTextSecondary, wordBreak: "break-word" }}>
                    {card.subtitle(row)}
                  </div>
                )}
                {card.tags && <div style={{ marginTop: 8 }}>{card.tags(row)}</div>}
                {fields.length > 0 && (
                  <div style={{ marginTop: 8, fontSize: 12 }}>
                    {fields.map((f) => (
                      <div key={f.label}>
                        <span style={{ color: token.colorTextSecondary }}>{f.label}: </span>
                        {f.value(row)}
                      </div>
                    ))}
                  </div>
                )}
              </Card>
            );
          })}
        </div>
      )}
      {/* Mesmo desenho da tabela: total à esquerda e paginação à direita (compacta no celular). */}
      <div
        style={{
          marginTop: 16,
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          flexWrap: "wrap",
          gap: 8,
        }}
      >
        {totalText}
        {pagination && (
          <Pagination
            size="small"
            showLessItems
            current={pagination.current}
            pageSize={pagination.pageSize}
            total={pagination.total}
            showSizeChanger={false}
            onChange={pagination.onChange}
          />
        )}
      </div>
    </Spin>
  );
}
