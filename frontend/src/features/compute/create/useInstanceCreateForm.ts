import { useMutation } from "@tanstack/react-query";
import { useRef, useState } from "react";
import { useNavigate } from "react-router";
import { isDefinitiveApiRejection, unwrapApiResult } from "../../../api/apiErrors.ts";
import {
  type CreateInstanceInput,
  type InstanceSize,
  type InstanceTemplate,
  instanceApi,
} from "../../../api/compute.ts";
import type { copyText } from "../../../lib/copyText.ts";
import type { BorrowerOwner } from "../../identity/public.ts";
import type { SubmitOperation } from "../../operation/public.ts";
import { generateIdempotencyKey, prepareOperationSubmission } from "../../operation/public.ts";

const selectId = (selectedId: string, firstId: string | undefined): string => {
  if (selectedId.length > 0) {
    return selectedId;
  }
  if (firstId !== undefined) {
    return firstId;
  }
  return "";
};

interface CreateFormState {
  readonly name: string;
  readonly templateId: string;
  readonly sizeId: string;
  readonly onNameChange: (value: string) => void;
  readonly onTemplateChange: (value: string) => void;
  readonly onSizeChange: (value: string) => void;
  readonly onCreate: () => void;
  readonly busy: boolean;
  readonly error: string | undefined;
  readonly copyFeedback: string | undefined;
  readonly onRetry: () => void;
  readonly onCopyError: () => Promise<void>;
}

const resetSubmission = (
  setSubmission: (value: SubmitOperation | undefined) => void,
  setError: (value: string | undefined) => void,
  clearCopyFeedback: () => void,
): void => {
  setSubmission(undefined);
  setError(undefined);
  clearCopyFeedback();
};

interface CreateFormValues {
  readonly name: string;
  readonly templateId: string;
  readonly sizeId: string;
  readonly onNameChange: (value: string) => void;
  readonly onTemplateChange: (value: string) => void;
  readonly onSizeChange: (value: string) => void;
}

const useCreateFormValues = (): CreateFormValues => {
  const [name, setName] = useState("");
  const [templateId, setTemplateId] = useState("");
  const [sizeId, setSizeId] = useState("");
  return {
    name,
    onNameChange: (value: string): void => setName(value),
    onSizeChange: (value: string): void => setSizeId(value),
    onTemplateChange: (value: string): void => setTemplateId(value),
    sizeId,
    templateId,
  };
};

interface CreateErrorCopy {
  readonly feedback: string | undefined;
  readonly onCopy: () => Promise<void>;
  readonly clear: () => void;
}

const useCreateErrorCopy = (
  clipboard: typeof copyText,
  name: string,
  error: string | undefined,
): CreateErrorCopy => {
  const [feedback, setFeedback] = useState<string | undefined>(undefined);
  const onCopy = async (): Promise<void> => {
    if (error === undefined) {
      return;
    }
    setFeedback(undefined);
    try {
      await clipboard(`画面: ${globalThis.location.href}\nVM 名: ${name.trim()}\nエラー: ${error}`);
      setFeedback("相談用の情報をコピーしました。");
    } catch {
      setFeedback("情報をコピーできませんでした。");
    }
  };
  const clear = (): void => setFeedback(undefined);
  return { clear, feedback, onCopy };
};

interface UseCreateFormOptions {
  readonly owner: BorrowerOwner;
  readonly templates: readonly InstanceTemplate[] | undefined;
  readonly sizes: readonly InstanceSize[] | undefined;
  readonly clipboard: typeof copyText;
}

const createInputHandlers = (options: {
  readonly values: CreateFormValues;
  readonly setSubmission: (value: SubmitOperation | undefined) => void;
  readonly setError: (value: string | undefined) => void;
  readonly clearCopyFeedback: () => void;
}): Pick<CreateFormState, "onNameChange" | "onTemplateChange" | "onSizeChange"> => {
  const onNameChange = (value: string): void => {
    options.values.onNameChange(value);
    resetSubmission(options.setSubmission, options.setError, options.clearCopyFeedback);
  };
  const onTemplateChange = (value: string): void => {
    options.values.onTemplateChange(value);
    resetSubmission(options.setSubmission, options.setError, options.clearCopyFeedback);
  };
  const onSizeChange = (value: string): void => {
    options.values.onSizeChange(value);
    resetSubmission(options.setSubmission, options.setError, options.clearCopyFeedback);
  };
  return { onNameChange, onSizeChange, onTemplateChange };
};

const prepareCreate = (borrowerId: string, input: CreateInstanceInput): SubmitOperation =>
  prepareOperationSubmission(generateIdempotencyKey, (key) =>
    instanceApi.createInstance(borrowerId, input, key),
  );

const useCreateForm = ({
  owner,
  templates,
  sizes,
  clipboard,
}: UseCreateFormOptions): CreateFormState => {
  const navigate = useNavigate();
  const isSubmittingRef = useRef<boolean>(false);
  const values = useCreateFormValues();
  const [submission, setSubmission] = useState<SubmitOperation | undefined>(undefined);
  const [error, setError] = useState<string | undefined>(undefined);
  const errorCopy = useCreateErrorCopy(clipboard, values.name, error);
  const mutation = useMutation({
    mutationFn: async (): Promise<string> => {
      const input: CreateInstanceInput = {
        keyLookupEnabled: true,
        name: values.name.trim(),
        sizeId: selectId(values.sizeId, sizes?.[0]?.id),
        templateId: selectId(values.templateId, templates?.[0]?.id),
      };
      const send = submission ?? prepareCreate(owner.id, input);
      setSubmission(() => send);
      const operation = unwrapApiResult(await send());
      return operation.target.id;
    },
    onMutate: (): void => {
      setError(undefined);
      errorCopy.clear();
    },
    onError: (cause: Error): void => {
      setError(cause.message);
      if (isDefinitiveApiRejection(cause)) {
        setSubmission(undefined);
      }
    },
    onSuccess: async (instanceId: string): Promise<void> => {
      await navigate(`/borrower/vms/${encodeURIComponent(instanceId)}`);
    },
  });
  const inputHandlers = createInputHandlers({
    clearCopyFeedback: errorCopy.clear,
    setError,
    setSubmission,
    values,
  });
  const create = (): void => {
    if (isSubmittingRef.current) {
      return;
    }
    isSubmittingRef.current = true;
    mutation.mutate(undefined, {
      onSettled: (): void => {
        isSubmittingRef.current = false;
      },
    });
  };
  return {
    busy: mutation.isPending,
    copyFeedback: errorCopy.feedback,
    error,
    name: values.name,
    onCopyError: errorCopy.onCopy,
    onCreate: create,
    ...inputHandlers,
    onRetry: create,
    sizeId: selectId(values.sizeId, sizes?.[0]?.id),
    templateId: selectId(values.templateId, templates?.[0]?.id),
  };
};

export type { CreateFormState };
export { useCreateForm };
