import { createBrowserRouter, Navigate } from "react-router-dom";
import { AuthLayout } from "./AuthLayout";
import { AppLayout } from "./AppLayout";
import { ProtectedRoute } from "./ProtectedRoute";
import { RequirePermission } from "./RequirePermission";
import { lazyScreen } from "./lazyScreen";
import { LoginPage } from "@/pages/auth/LoginPage";

// Só o login entra no pacote inicial; as demais telas baixam quando a rota abre.
const placeholderPage = lazyScreen(() => import("@/pages/PlaceholderPage"), "PlaceholderPage");
const forgotPasswordPage = lazyScreen(() => import("@/pages/auth/ForgotPasswordPage"), "ForgotPasswordPage");
const resetPasswordPage = lazyScreen(() => import("@/pages/auth/ResetPasswordPage"), "ResetPasswordPage");
const changePasswordPage = lazyScreen(() => import("@/pages/auth/ChangePasswordPage"), "ChangePasswordPage");
const crmDashboardPage = lazyScreen(() => import("@/pages/dashboard/CrmDashboardPage"), "CrmDashboardPage");
const customersListPage = lazyScreen(() => import("@/pages/customers/CustomersListPage"), "CustomersListPage");
const createCustomerPage = lazyScreen(() => import("@/pages/customers/CreateCustomerPage"), "CreateCustomerPage");
const editCustomerPage = lazyScreen(() => import("@/pages/customers/EditCustomerPage"), "EditCustomerPage");
const suppliersListPage = lazyScreen(() => import("@/pages/suppliers/SuppliersListPage"), "SuppliersListPage");
const createSupplierPage = lazyScreen(() => import("@/pages/suppliers/CreateSupplierPage"), "CreateSupplierPage");
const editSupplierPage = lazyScreen(() => import("@/pages/suppliers/EditSupplierPage"), "EditSupplierPage");
const usersListPage = lazyScreen(() => import("@/pages/users/UsersListPage"), "UsersListPage");
const createUserPage = lazyScreen(() => import("@/pages/users/CreateUserPage"), "CreateUserPage");
const editUserPage = lazyScreen(() => import("@/pages/users/EditUserPage"), "EditUserPage");
const integrationsPage = lazyScreen(() => import("@/pages/settings/IntegrationsPage"), "IntegrationsPage");
const systemEmailPage = lazyScreen(() => import("@/pages/settings/email/SystemEmailPage"), "SystemEmailPage");
const auditLogsPage = lazyScreen(() => import("@/pages/settings/audit/AuditLogsPage"), "AuditLogsPage");
const rolesAndPermissionsPage = lazyScreen(() => import("@/pages/settings/RolesAndPermissionsPage"), "RolesAndPermissionsPage");
const createRolePage = lazyScreen(() => import("@/pages/settings/roles/CreateRolePage"), "CreateRolePage");
const editRolePage = lazyScreen(() => import("@/pages/settings/roles/EditRolePage"), "EditRolePage");
const createPermissionPage = lazyScreen(() => import("@/pages/settings/permissions/CreatePermissionPage"), "CreatePermissionPage");
const editPermissionPage = lazyScreen(() => import("@/pages/settings/permissions/EditPermissionPage"), "EditPermissionPage");
const companiesListPage = lazyScreen(() => import("@/pages/settings/companies/CompaniesListPage"), "CompaniesListPage");
const createCompanyPage = lazyScreen(() => import("@/pages/settings/companies/CreateCompanyPage"), "CreateCompanyPage");
const editCompanyPage = lazyScreen(() => import("@/pages/settings/companies/EditCompanyPage"), "EditCompanyPage");

export const router = createBrowserRouter([
  {
    element: <AuthLayout />,
    children: [
      { path: "/login", element: <LoginPage /> },
      { path: "/forgot-password", element: forgotPasswordPage },
      { path: "/reset-password", element: resetPasswordPage },
    ],
  },
  {
    element: <ProtectedRoute />,
    children: [
      {
        // Troca de senha obrigatória: o ProtectedRoute leva para cá quem tem must_change_password.
        element: <AuthLayout />,
        children: [{ path: "/change-password", element: changePasswordPage }],
      },
      {
        element: <AppLayout />,
        children: [
          { index: true, element: <Navigate to="/dashboard" replace /> },
          { path: "dashboard", element: crmDashboardPage },
          {
            // Precisa bater com o href real semeado em menu_items (os dois itens "Clientes" -> /customers).
            path: "customers",
            children: [
              {
                element: <RequirePermission permission="customers.view" />,
                children: [{ index: true, element: customersListPage }],
              },
              {
                element: <RequirePermission permission="customers.create" />,
                children: [{ path: "create", element: createCustomerPage }],
              },
              {
                element: <RequirePermission permission="customers.edit" />,
                children: [{ path: ":id/edit", element: editCustomerPage }],
              },
            ],
          },
          {
            // Precisa bater com o href real semeado em menu_items (os dois itens "Fornecedores" -> /suppliers).
            path: "suppliers",
            children: [
              {
                element: <RequirePermission permission="suppliers.view" />,
                children: [{ index: true, element: suppliersListPage }],
              },
              {
                element: <RequirePermission permission="suppliers.create" />,
                children: [{ path: "create", element: createSupplierPage }],
              },
              {
                element: <RequirePermission permission="suppliers.edit" />,
                children: [{ path: ":id/edit", element: editSupplierPage }],
              },
            ],
          },
          {
            // Precisa bater com o href real semeado em menu_items ("Empresas" -> /settings/companies).
            path: "settings/companies",
            children: [
              {
                element: <RequirePermission permission="companies.view" />,
                children: [{ index: true, element: companiesListPage }],
              },
              {
                element: <RequirePermission permission="companies.create" />,
                children: [{ path: "create", element: createCompanyPage }],
              },
              {
                element: <RequirePermission permission="companies.edit" />,
                children: [{ path: ":id/edit", element: editCompanyPage }],
              },
            ],
          },
          {
            // Precisa bater com o href real semeado em menu_items ("Usuários" -> /settings/users).
            path: "settings/users",
            children: [
              {
                element: <RequirePermission permission="users.view" />,
                children: [{ index: true, element: usersListPage }],
              },
              {
                element: <RequirePermission permission="users.create" />,
                children: [{ path: "create", element: createUserPage }],
              },
              {
                element: <RequirePermission permission="users.edit" />,
                children: [{ path: ":id/edit", element: editUserPage }],
              },
            ],
          },
          {
            // Precisa bater com o href real semeado em menu_items ("Integrações" -> /settings/integrations).
            path: "settings/integrations",
            element: <RequirePermission permission="integrations.view" />,
            children: [{ index: true, element: integrationsPage }],
          },
          {
            // Precisa bater com o href real semeado em menu_items ("E-mail do sistema" -> /settings/email).
            path: "settings/email",
            element: <RequirePermission permission="system_settings.view" />,
            children: [{ index: true, element: systemEmailPage }],
          },
          {
            // Precisa bater com o href real semeado em menu_items ("Auditoria" -> /settings/audit).
            path: "settings/audit",
            element: <RequirePermission permission="audit.view" />,
            children: [{ index: true, element: auditLogsPage }],
          },
          {
            // Precisa bater com o href real semeado em menu_items
            // ("Perfis e Permissões" -> /settings/roles, gate roles.view — mesma
            // permissão que já abre o menu pro ADMIN; admin.create_permissions
            // fica reservado pro CRUD de /menu-items, dev-only).
            path: "settings/roles",
            children: [
              {
                element: <RequirePermission permission="roles.view" />,
                children: [{ index: true, element: rolesAndPermissionsPage }],
              },
              {
                element: <RequirePermission permission="roles.create" />,
                children: [{ path: "create", element: createRolePage }],
              },
              {
                element: <RequirePermission permission="roles.edit" />,
                children: [{ path: ":id/edit", element: editRolePage }],
              },
            ],
          },
          {
            path: "settings/permissions",
            children: [
              {
                element: <RequirePermission permission="permissions.create" />,
                children: [{ path: "create", element: createPermissionPage }],
              },
              {
                element: <RequirePermission permission="permissions.edit" />,
                children: [{ path: ":id/edit", element: editPermissionPage }],
              },
            ],
          },
          { path: "*", element: placeholderPage },
        ],
      },
    ],
  },
], {
  // Opt-in antecipado nas flags da v7 pra sumir com os warnings de depreciação
  // no console (react-router-dom 6.28 já implementa o comportamento, só
  // precisa habilitar). v7_startTransition é flag de <RouterProvider>, não
  // do router em si — vai em App.tsx.
  future: {
    v7_relativeSplatPath: true,
    v7_fetcherPersist: true,
    v7_normalizeFormMethod: true,
    v7_partialHydration: true,
    v7_skipActionErrorRevalidation: true,
  },
});
