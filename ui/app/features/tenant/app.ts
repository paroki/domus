import { Building2 } from "lucide-react";

import type { AppDef } from "~/shared/app-def";

export const app: AppDef = {
  id: "tenant",
  path: "/tenant",
  order: 7,
  plate: 5,
  icon: Building2,
  roles: ["user:super-admin", "tenant:keuskupan-admin", "tenant:paroki-admin"],
};
