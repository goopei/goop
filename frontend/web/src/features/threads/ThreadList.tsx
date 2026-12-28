import { useEffect, useState } from "react";
import { api } from "../../api/client";
import AppList from "../apps/AppList/AppList";
import AppRow from "../apps/AppList/AppRow";
import RepoIcon from "./RepoIcon";
import { threadRepo, type Thread } from "./ThreadView";

// The user's threads, newest first; click one to open it. Nothing shows until there is one.
// It lists what exists when it mounts, and home remounts it, so a new thread is there on return.
export default function ThreadList({ onOpen }: { onOpen: (id: string) => void }) {
  const [threads, setThreads] = useState<Thread[]>([]);
  useEffect(() => {
    let current = true;
    api
      .GET("/threads")
      .then(({ data }) => current && data && setThreads(data.threads ?? []))
      // The list is an extra on home: without it, home still works.
      .catch(() => {});
    return () => {
      current = false;
    };
  }, []);

  if (threads.length === 0) return null;
  return (
    <AppList title="Threads">
      {threads.map((thread) => (
        <AppRow
          key={thread.id}
          icon={<RepoIcon />}
          summary={thread.title}
          time={threadRepo(thread)}
          onOpen={() => onOpen(thread.id)}
        />
      ))}
    </AppList>
  );
}
