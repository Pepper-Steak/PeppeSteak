import type {
  ConsoleLending as ApiConsoleLending,
  ConsoleLendingStatus as ApiConsoleLendingStatus,
  ConsoleReads as ApiConsoleReads,
  NoConsoleLending as ApiNoConsoleLending,
} from "../../api/lending.ts";

export type ConsoleLendingStatus = ApiConsoleLendingStatus;

export type ConsoleLending = ApiConsoleLending;

export type NoConsoleLending = ApiNoConsoleLending;

export type Lending = ConsoleLending | NoConsoleLending;

export type ConsoleReads = ApiConsoleReads;
