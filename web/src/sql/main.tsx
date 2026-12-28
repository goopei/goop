import { useState, type FormEvent } from "react";
import { createRoot } from "react-dom/client";
import ThemeToggle from "../app/theme/ThemeToggle";
import useTheme from "../app/theme/useTheme";
import { post } from "../sandbox/api";
import "../styles/theme.css";
import "../styles/global.css";
import "../sandbox/sandbox.css";
import "./sql.css";

type Result = { columns: string[]; rows: unknown[][]; truncated: boolean };

const cell = (value: unknown) =>
  value === null ? "NULL" : typeof value === "object" ? JSON.stringify(value) : String(value);

function Sql() {
  const { theme, toggleTheme } = useTheme();
  const [query, setQuery] = useState("SELECT * FROM sandboxes LIMIT 50");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [result, setResult] = useState<Result | null>(null);

  async function run(event?: FormEvent) {
    event?.preventDefault();
    if (!query.trim() || busy) return;
    setBusy(true);
    setError("");
    try {
      setResult(await (await post("/api/dev/sql", { query })).json());
    } catch (e) {
      setResult(null);
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="sandbox">
      <ThemeToggle theme={theme} onToggle={toggleTheme} />
      <header className="sandbox-header">
        <h1>
          <a href="/" aria-label="Goop home">goop</a> <span>/ sql</span>
        </h1>
        <p role="status">
          {busy
            ? "Running…"
            : result &&
              `${result.rows.length} row${result.rows.length === 1 ? "" : "s"}` +
                (result.truncated ? " (more were cut off)" : "")}
        </p>
      </header>
      <form className="sql-form" onSubmit={run}>
        <label htmlFor="sql-query" className="sandbox-sr">SQL statement</label>
        <textarea
          id="sql-query"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) run();
          }}
          rows={5}
          autoFocus
          autoCapitalize="off"
          spellCheck={false}
        />
        <button type="submit" className="sandbox-button" disabled={busy}>
          Run
        </button>
      </form>
      {error && <p className="sandbox-alert" role="alert">{error}</p>}
      <div className="sandbox-log sql-result" tabIndex={0} aria-label="Query result">
        {result &&
          (result.columns.length === 0 ? (
            "Done."
          ) : (
            <table>
              <thead>
                <tr>
                  {result.columns.map((name, i) => (
                    <th key={i} scope="col">{name}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {result.rows.map((row, i) => (
                  <tr key={i}>
                    {row.map((value, j) => (
                      <td key={j} className={value === null ? "sql-null" : undefined}>
                        {cell(value)}
                      </td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          ))}
      </div>
    </main>
  );
}

createRoot(document.getElementById("root")!).render(<Sql />);
