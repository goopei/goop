// The Goop API client. Its types are generated in server/api-server/client; see its client.go.
import createClient from "openapi-fetch";
import type { paths } from "../../../server/api-server/client/schema";

export const api = createClient<paths>({ baseUrl: "/api" });
