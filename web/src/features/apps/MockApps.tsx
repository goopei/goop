import { useState } from "react";
import AppButton from "./AppList/AppButton";
import AppList from "./AppList/AppList";
import AppProgress from "./AppList/AppProgress";
import AppRow from "./AppList/AppRow";

export const DECISIONS = ["pr", "expense"] as const;
export type DecisionId = (typeof DECISIONS)[number];

const icons = {
  pr: (
    <svg viewBox="0 0 24 24">
      <circle cx="6" cy="6" r="2.5" />
      <circle cx="6" cy="18" r="2.5" />
      <circle cx="18" cy="8" r="2.5" />
      <path d="M6 8.5v7M18 10.5c0 4-6 3-10 5.5" />
    </svg>
  ),
  expense: (
    <svg viewBox="0 0 24 24">
      <path d="M6 3h12v18l-3-2-3 2-3-2-3 2z" />
      <path d="M9 8h6M9 12h6" />
    </svg>
  ),
  code: (
    <svg viewBox="0 0 24 24">
      <path d="m8 8-4 4 4 4M16 8l4 4-4 4" />
    </svg>
  ),
  mail: (
    <svg viewBox="0 0 24 24">
      <rect x="3" y="5" width="18" height="14" rx="2" />
      <path d="m3 7 9 6 9-6" />
    </svg>
  ),
};

const decisions = {
  pr: {
    name: "Pull request",
    summary: "Redirect fix is ready to merge",
    time: "4 min ago",
  },
  expense: {
    name: "Expenses",
    summary: "Was the $86 dinner a work expense?",
    time: "1 hr ago",
  },
};

type MockAppsProps = {
  /** Decisions the user has not answered yet. */
  waiting: readonly DecisionId[];
  onResolve: (id: DecisionId) => void;
  /** Something is unfolded above: list everything else as "Also waiting". */
  folded: boolean;
  /** Fold back to home, where the row then sits expanded. */
  onFold: () => void;
  /** Hidden while the terminal itself is unfolded. */
  onWatchBuild?: () => void;
};

// shortcut: canned apps whose answers only clear the row, replace with real app data when it exists.
export default function MockApps({
  waiting,
  onResolve,
  folded,
  onFold,
  onWatchBuild,
}: MockAppsProps) {
  const [expanded, setExpanded] = useState<DecisionId | null>(null);

  const background = (
    <>
      {onWatchBuild && (
        <AppRow
          icon={icons.code}
          summary="Adding dark mode to settings"
          time="Step 3 of 5"
        >
          <AppProgress value={3} />
          <AppButton variant="link" onClick={onWatchBuild}>
            Watch
          </AppButton>
        </AppRow>
      )}
      <AppRow
        icon={icons.mail}
        summary="Read 12 email threads — 2 need a reply"
        time={folded ? "Just now" : undefined}
      >
        <AppButton variant="link">Open digest</AppButton>
      </AppRow>
    </>
  );

  if (folded) {
    return (
      <AppList title="Also waiting">
        {waiting.map((id) => (
          <AppRow
            key={id}
            icon={icons[id]}
            summary={decisions[id].summary}
            time={`${decisions[id].name} · ${decisions[id].time}`}
          >
            <AppButton
              variant="link"
              onClick={() => {
                setExpanded(id);
                onFold();
              }}
            >
              Open
            </AppButton>
          </AppRow>
        ))}
        {background}
      </AppList>
    );
  }

  const row = (id: DecisionId, hint: string) => ({
    ...decisions[id],
    icon: icons[id],
    hint,
    expanded: expanded === id,
    onToggle: () => setExpanded(expanded === id ? null : id),
  });
  const resolve = (id: DecisionId) => () => onResolve(id);

  return (
    <>
      {waiting.length > 0 && (
        <AppList
          variant="card"
          title={
            <>
              <span className="app-section-dot" aria-hidden="true" />
              Needs you · {waiting.length}
            </>
          }
        >
          {waiting.includes("pr") && (
            <AppRow {...row("pr", "Yes or no")}>
              <p>
                Login now sends you back to the page you came from instead of
                always landing on Home. 2 files changed, tests pass.
              </p>
              <div className="app-row-actions">
                <AppButton variant="primary" onClick={resolve("pr")}>
                  Approve &amp; merge
                </AppButton>
                <AppButton onClick={resolve("pr")}>Ask for changes</AppButton>
                {/* shortcut: the diff view is not built yet, enable when the PR unfold exists. */}
                <AppButton variant="link" disabled>
                  See the diff
                </AppButton>
              </div>
            </AppRow>
          )}
          {waiting.includes("expense") && (
            <AppRow {...row("expense", "3 options")}>
              <p>A card charge of $86.00 from last night. Pick how to file it.</p>
              <div className="app-row-options">
                <AppButton
                  variant="option"
                  description="Add it to this month’s report"
                  onClick={resolve("expense")}
                >
                  Work
                </AppButton>
                <AppButton
                  variant="option"
                  description="Leave it off the report"
                  onClick={resolve("expense")}
                >
                  Personal
                </AppButton>
                <AppButton
                  variant="option"
                  description="Part work, part personal"
                  onClick={resolve("expense")}
                >
                  Split it
                </AppButton>
              </div>
            </AppRow>
          )}
        </AppList>
      )}
      <AppList title="In the background">{background}</AppList>
    </>
  );
}
