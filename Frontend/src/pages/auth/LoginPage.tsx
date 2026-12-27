import { useEffect, useState } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { Controller, useForm } from "react-hook-form";
import { Button, Input, Typography } from "antd";
import { Link, useNavigate } from "react-router-dom";
import { isAxiosError } from "axios";
import { useAuth } from "@/contexts/AuthContext";
import { FormField } from "@/components/common/FormField";
import { useFeedback } from "@/hooks/useFeedback";
import { getApiErrorMessage, isUnavailableError } from "@/utils/api-error";
import { loginSchema, type LoginFormValues } from "@/schemas/login-schema";

const { Title, Paragraph } = Typography;

export function LoginPage() {
  const { login, isAuthenticated } = useAuth();
  const navigate = useNavigate();
  const feedback = useFeedback();
  const [submitting, setSubmitting] = useState(false);

  const {
    control,
    handleSubmit,
    formState: { errors },
  } = useForm<LoginFormValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: { username: "", password: "" },
  });

  useEffect(() => {
    if (isAuthenticated) navigate("/dashboard", { replace: true });
  }, [isAuthenticated, navigate]);

  const onSubmit = async (values: LoginFormValues) => {
    setSubmitting(true);
    try {
      await login({ username: values.username, password: values.password });
      navigate("/dashboard", { replace: true });
    } catch (error) {
      // 429 = limite de tentativas por IP (o texto do servidor diz quanto esperar); "inativo" só vem
      // para quem acertou a senha. As outras recusas (4xx) têm sempre a mesma mensagem, para não revelar quais
      // usuários existem. Sistema fora do ar e erro do servidor não dizem nada sobre a senha.
      const status = isAxiosError(error) ? error.response?.status : undefined;
      if (status === 429) {
        feedback.error(getApiErrorMessage(error, "Muitas tentativas. Aguarde alguns minutos."));
      } else if (isAxiosError(error) && /inativo/i.test(String(error.response?.data?.error ?? ""))) {
        feedback.error("Usuário inativo. Procure o administrador do sistema.");
      } else if (status !== undefined && status >= 400 && status < 500) {
        feedback.error("Usuário ou senha inválidos.");
      } else if (isUnavailableError(error)) {
        feedback.error(getApiErrorMessage(error, ""));
      } else {
        feedback.error("Não foi possível entrar agora. Tente novamente em alguns minutos.");
      }
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div>
      <Title level={3} style={{ marginTop: 0, marginBottom: 6 }}>
        Bem-vindo de volta
      </Title>
      <Paragraph type="secondary" style={{ marginBottom: 28 }}>
        Entre com sua conta para continuar
      </Paragraph>

      <form onSubmit={handleSubmit(onSubmit)} noValidate>
        <FormField label="Usuário ou e-mail" error={errors.username}>
          <Controller
            name="username"
            control={control}
            render={({ field }) => (
              <Input
                {...field}
                size="large"
                placeholder="seu.usuario ou voce@empresa.com"
                autoComplete="username"
                autoFocus
              />
            )}
          />
        </FormField>

        <FormField label="Senha" error={errors.password}>
          <Controller
            name="password"
            control={control}
            render={({ field }) => (
              <Input.Password {...field} size="large" placeholder="••••••••" />
            )}
          />
        </FormField>

        <div
          style={{
            display: "flex",
            justifyContent: "flex-end",
            alignItems: "center",
            margin: "-4px 0 22px",
          }}
        >
          <Link to="/forgot-password">Esqueceu a senha?</Link>
        </div>

        <Button type="primary" htmlType="submit" size="large" block loading={submitting}>
          Entrar
        </Button>
      </form>
    </div>
  );
}
