import { useEffect, useRef, useState, type KeyboardEvent } from "react";
import { api } from "../../api/client";
import RepoIcon from "./RepoIcon";

type RepoPickerProps = {
  repo: string;
  onChange: (repo: string) => void;
};

// The composer's repo chip and its menu: which of the user's GitHub repositories the work is on.
export default function RepoPicker({ repo, onChange }: RepoPickerProps) {
  // undefined while loading, "github" when the user has to connect it, "failed" when it broke.
  const [repos, setRepos] = useState<string[] | "github" | "failed">();
  const [open, setOpen] = useState(false);
  const [filter, setFilter] = useState("");
  const chipRef = useRef<HTMLButtonElement>(null);

  function load() {
    setRepos(undefined);
    api
      .GET("/repos")
      .then(({ data, response }) => {
        if (data) {
          const found = data.repos ?? [];
          setRepos(found);
          // A remembered repo the user can no longer reach is not offered.
          if (!found.includes(repo)) onChange(found[0] ?? "");
        } else setRepos(response.status === 401 ? "github" : "failed");
      })
      .catch(() => setRepos("failed"));
  }
  // Once: the list does not depend on the repo chosen from it.
  useEffect(load, []);

  if (repos === "github") {
    return (
      <a className="repo-chip" href="/api/connect/github/start?return_to=/">
        <RepoIcon />
        Connect GitHub to pick a repo
      </a>
    );
  }
  if (!Array.isArray(repos)) {
    return (
      <button
        type="button"
        className="repo-chip"
        disabled={repos === undefined}
        onClick={load}
      >
        <RepoIcon />
        {repos === undefined ? "Loading repos…" : "Repos did not load. Retry"}
      </button>
    );
  }

  const shown = repos.filter((name) =>
    name.toLowerCase().includes(filter.trim().toLowerCase()),
  );

  function close() {
    setOpen(false);
    setFilter("");
  }

  function pick(name: string) {
    close();
    onChange(name);
  }

  function handleKeyDown(event: KeyboardEvent<HTMLDivElement>) {
    if (event.key === "Escape") {
      close();
      chipRef.current?.focus();
    } else if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      // Arrows walk the search box and the options, in order.
      event.preventDefault();
      const stops = [
        ...event.currentTarget.querySelectorAll<HTMLElement>("input, li button"),
      ];
      const at = stops.indexOf(document.activeElement as HTMLElement);
      stops[at + (event.key === "ArrowDown" ? 1 : -1)]?.focus();
    }
  }

  return (
    <div
      className="repo-picker"
      onBlur={(event) => {
        if (!event.currentTarget.contains(event.relatedTarget)) close();
      }}
    >
      <button
        ref={chipRef}
        type="button"
        className="repo-chip"
        aria-haspopup="true"
        aria-expanded={open}
        onClick={() => (open ? close() : setOpen(true))}
      >
        <RepoIcon />
        {repo || "Pick a repo"}
        <svg className="repo-chip-chevron" viewBox="0 0 24 24" aria-hidden="true">
          <path d="m6 9 6 6 6-6" />
        </svg>
      </button>
      {open && (
        <div className="repo-menu" onKeyDown={handleKeyDown}>
          <input
            autoFocus
            type="search"
            aria-label="Find a repo"
            placeholder="Find a repo"
            value={filter}
            onChange={(event) => setFilter(event.currentTarget.value)}
            onKeyDown={(event) => {
              if (event.key === "Enter") {
                // Never the composer's form: Enter here picks the first match.
                event.preventDefault();
                if (shown[0]) pick(shown[0]);
              }
            }}
          />
          <ul aria-label="Repos">
            {shown.map((name) => (
              <li key={name}>
                <button
                  type="button"
                  aria-current={name === repo}
                  onClick={() => pick(name)}
                >
                  <RepoIcon />
                  <span>{name}</span>
                </button>
              </li>
            ))}
            {shown.length === 0 && (
              <li className="repo-menu-empty">
                {repos.length === 0 ? "No repos yet" : "No repo matches"}
              </li>
            )}
          </ul>
          {/* shortcut: GitHub's list of installed apps; link to goop's own install page once its slug is in config. */}
          <a
            href="https://github.com/settings/installations"
            target="_blank"
            rel="noreferrer"
          >
            Add repos on GitHub
          </a>
        </div>
      )}
    </div>
  );
}
