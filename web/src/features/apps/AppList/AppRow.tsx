import { useId, type ReactNode } from "react";

type AppRowProps = {
  icon: ReactNode;
  /** What happened or what is being asked. */
  summary: string;
  /** The app it came from, shown under the summary on expandable rows. */
  name?: string;
  /** When, or how far along, e.g. "4 min ago" or "Step 3 of 5". */
  time?: string;
  /** Expandable rows only: the kind of answer wanted, e.g. "Yes or no". */
  hint?: string;
  expanded?: boolean;
  /** Makes the row expandable: children become the body revealed below it. */
  onToggle?: () => void;
  /** Makes the whole row a button that opens what it is about; takes no children. */
  onOpen?: () => void;
  /** Trailing progress or a link; the decision body when expandable. */
  children?: ReactNode;
};

export default function AppRow({
  icon,
  summary,
  name,
  time,
  hint,
  expanded = false,
  onToggle,
  onOpen,
  children,
}: AppRowProps) {
  const bodyId = useId();
  const tile = (
    <span className="app-row-icon" aria-hidden="true">
      {icon}
    </span>
  );

  if (!onToggle) {
    const Line = onOpen ? "button" : "div";
    return (
      <li className="app-row">
        <Line
          className="app-row-line"
          type={onOpen && "button"}
          onClick={onOpen}
        >
          {tile}
          <span className="app-row-summary">{summary}</span>
          {time && <span className="app-row-time">{time}</span>}
          {children}
        </Line>
      </li>
    );
  }

  return (
    <li className="app-row">
      <button
        type="button"
        className="app-row-line"
        aria-expanded={expanded}
        aria-controls={expanded ? bodyId : undefined}
        onClick={onToggle}
      >
        {tile}
        <span className="app-row-text">
          <span className="app-row-summary">{summary}</span>
          <span className="app-row-time">
            {[name, time].filter(Boolean).join(" · ")}
          </span>
        </span>
        <span className="app-row-hint">{hint}</span>
        <svg className="app-row-chevron" viewBox="0 0 24 24" aria-hidden="true">
          <path d="m6 9 6 6 6-6" />
        </svg>
      </button>
      {expanded && (
        <div id={bodyId} className="app-row-body">
          {children}
        </div>
      )}
    </li>
  );
}
