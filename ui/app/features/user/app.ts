import { UserCog } from "lucide-react";

import type { AppDef } from "~/shared/app-def";

export const app: AppDef = {
  id: "user",
  path: "/users",
  order: 7,
  plate: 6,
  icon: UserCog,
  roles: [
    "user:super-admin",
    "tenant:keuskupan-admin",
    "tenant:paroki-admin",
    "tenant:paroki-admin",
    "umat:admin",
    "org:admin",
  ],
};
