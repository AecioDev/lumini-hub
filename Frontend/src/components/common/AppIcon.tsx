import { Icon, type IconProps } from "@iconify/react/offline";
import { ICONS } from "./icons-data";

const NEUTRAL_ICON = "ph:circle";

interface AppIconProps extends Omit<IconProps, "icon"> {
  /** Nome no formato do banco, ex.: "ph:gear". Fora da lista ou vazio, mostra o ícone neutro. */
  name?: string;
}

// Único jeito de desenhar um ícone Iconify no app: usa só os desenhos de `icons-data.ts`.
// As demais propriedades são repassadas porque o Menu do antd acrescenta a própria classe no ícone.
export function AppIcon({ name, ...props }: AppIconProps) {
  const known = name && Object.prototype.hasOwnProperty.call(ICONS, name);
  return <Icon {...props} icon={ICONS[known ? name : NEUTRAL_ICON]} />;
}
