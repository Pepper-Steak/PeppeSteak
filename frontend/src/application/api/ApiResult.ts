export interface FieldError {
  readonly field: string;
  readonly code: string;
}

export type ApiFailure =
  | {
      readonly kind: "problem";
      readonly status: number;
      readonly code: string;
      readonly errors: readonly FieldError[];
    }
  | { readonly kind: "network" }
  | { readonly kind: "unexpected"; readonly status: number | undefined };

export type ApiResult<T> = { readonly kind: "success"; readonly data: T } | ApiFailure;
