import type { ReactNode } from "react";

type AppButtonProps = {
  /** "option" is one of several equal choices, with a line explaining it. */
  variant?: "primary" | "secondary" | "link" | "option";
  /** Second line of an "option". */
  description?: string;
  disabled?: boolean;
  onClick?: () => void;
  children: ReactNode;
};

export default function AppButton({
  variant = "secondary",
  description,
  disabled,
  onClick,
  children,
}: AppButtonProps) {
  return (
    <button
      type="button"
      className="app-button"
      data-variant={variant}
      disabled={disabled}
      onClick={onClick}
    >
      {description ? <strong>{children}</strong> : children}
      {description && <span>{description}</span>}
    </button>
  );
}
