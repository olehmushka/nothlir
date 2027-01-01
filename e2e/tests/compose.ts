import { execFileSync } from "node:child_process";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("../..", import.meta.url));

/** Runs Docker Compose for the application that compose.yaml describes, and returns what it prints. */
function compose(...words: string[]) {
  return execFileSync("docker", ["compose", ...words], { cwd: root, encoding: "utf8" });
}

/** Restarts the server and waits until it is healthy. Other tests must not run at the same time. */
export function restartServer() {
  compose("restart", "server");
  compose("up", "--detach", "--wait", "--no-recreate", "server");
}

/** One row in the table of changes (MAP-006). */
export interface ChangeRecord {
  user: string;
  time: string;
  command: string;
  before: unknown;
}

/** Reads the records of a tree from the database, the oldest first. No page shows them yet. */
export function recordsOf(tree: string): ChangeRecord[] {
  if (!/^[0-9a-f-]{36}$/.test(tree)) {
    throw new Error(`${tree} is not the ID of a tree`);
  }
  const query = `
    SELECT coalesce(json_agg(json_build_object(
      'user', changed_by, 'time', changed_at, 'command', command, 'before', before) ORDER BY changed_at), '[]')
    FROM nothlir.changes WHERE tree = '${tree}'`;
  const answer = compose(
    ...["exec", "-T", "database", "psql", "--username=postgres", "--dbname=nothlir"],
    ...["--no-psqlrc", "--tuples-only", "--no-align", "--set=ON_ERROR_STOP=1", `--command=${query}`],
  );
  return JSON.parse(answer) as ChangeRecord[];
}
