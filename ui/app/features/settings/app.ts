import { Settings } from "lucide-react";

import type { AppDef } from "~/shared/app-def";

export const app: AppDef = {
  id: "settings",
  path: "/settings",
  order: 8,
  plate: 4,
  icon: Settings,
  roles: [
    "user:super-admin",
    "tenant:keuskupan-admin",
    "tenant:paroki-admin",
    "ref:paroki-admin",
  ],
};
