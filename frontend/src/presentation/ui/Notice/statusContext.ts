import { createContext } from "react";

export const StatusContext = createContext<((message: string) => void) | undefined>(undefined);
