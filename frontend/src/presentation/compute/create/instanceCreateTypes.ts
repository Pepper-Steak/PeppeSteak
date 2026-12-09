interface InstanceTemplateOption {
  readonly id: string;
  readonly name: string;
}

interface InstanceSizeOption extends InstanceTemplateOption {
  readonly cpuCores: number;
  readonly memoryMiB: number;
  readonly storageGiB: number;
}

interface InstanceResourceLimit {
  readonly cpuCores: number;
  readonly memoryMiB: number;
  readonly storageGiB: number;
  readonly instanceCount: number;
}

type InstanceCreateLending =
  | { readonly kind: "none" }
  | {
      readonly kind: "present";
      readonly status: "active" | "paused" | "terminating" | "terminated";
      readonly limits: InstanceResourceLimit;
      readonly usage: InstanceResourceLimit;
    };

interface CommonProps {
  readonly ownerLabel: string | undefined;
}

interface ErrorProps extends CommonProps {
  readonly state: "error";
  readonly message: string;
  readonly errors: readonly (Error | null | undefined)[];
  readonly onRetry: () => void;
}

interface ReadyProps extends CommonProps {
  readonly state: "ready";
  readonly lending: InstanceCreateLending;
  readonly availability: {
    readonly allowed: boolean;
    readonly issue:
      | "no-lending"
      | "no-size"
      | "paused"
      | "ended"
      | "max-reached"
      | "no-capacity"
      | undefined;
  };
  readonly templates: readonly InstanceTemplateOption[];
  readonly sizes: readonly InstanceSizeOption[];
  readonly name: string;
  readonly templateId: string;
  readonly sizeId: string;
  readonly busy: boolean;
  readonly error: string | undefined;
  readonly copyFeedback: string | undefined;
  readonly onNameChange: (value: string) => void;
  readonly onTemplateChange: (value: string) => void;
  readonly onSizeChange: (value: string) => void;
  readonly onCreate: () => void;
  readonly onRetry: () => void;
  readonly onCopyError: () => Promise<void>;
}

type InstanceCreateProps =
  | (CommonProps & { readonly state: "no-owner" })
  | (CommonProps & { readonly state: "loading" })
  | ErrorProps
  | ReadyProps;

type InstanceCreateReadyProps = Extract<InstanceCreateProps, { readonly state: "ready" }>;

export type {
  InstanceCreateLending,
  InstanceCreateProps,
  InstanceCreateReadyProps,
  InstanceSizeOption,
  InstanceTemplateOption,
};
