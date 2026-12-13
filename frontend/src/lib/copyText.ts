export interface CopyTextPort {
  readonly copy: (text: string) => Promise<void>;
}
