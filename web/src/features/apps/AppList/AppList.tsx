import { useId, type ReactNode } from "react";
import "./AppList.css";

type AppListProps = {
  /** Section heading, e.g. "Needs you · 2". */
  title: ReactNode;
  /** "card" lifts the rows onto a surface: these need the user. */
  variant?: "card" | "plain";
  /** AppRow elements, most urgent first. */
  children: ReactNode;
};

export default function AppList({
  title,
  variant = "plain",
  children,
}: AppListProps) {
  const headingId = useId();
  return (
    <section className="app-section" aria-labelledby={headingId}>
      <h2 id={headingId}>{title}</h2>
      <ul className="app-list" data-variant={variant}>
        {children}
      </ul>
    </section>
  );
}
