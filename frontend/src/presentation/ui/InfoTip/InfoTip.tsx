import { Info } from "lucide-react";
import {
  type PointerEvent,
  type ReactElement,
  type ReactNode,
  useEffect,
  useId,
  useLayoutEffect,
  useState,
} from "react";
import { Icon } from "../Icon/Icon.tsx";
import "./InfoTip.css";

/** 開いている間だけ、Esc と外側を押したときに閉じる。 */
const useDismiss = (
  isOpen: boolean,
  anchor: HTMLElement | undefined,
  setOpen: (isOpen: boolean) => void,
): void => {
  useEffect(() => {
    if (!isOpen) {
      return;
    }
    const handleKey = (event: KeyboardEvent): void => {
      if (event.key === "Escape") {
        setOpen(false);
      }
    };
    const handlePointer = (event: globalThis.PointerEvent): void => {
      if (!(event.target instanceof Node && anchor?.contains(event.target) === true)) {
        setOpen(false);
      }
    };
    document.addEventListener("keydown", handleKey);
    document.addEventListener("pointerdown", handlePointer);
    return (): void => {
      document.removeEventListener("keydown", handleKey);
      document.removeEventListener("pointerdown", handlePointer);
    };
  }, [isOpen, anchor, setOpen]);
};

/** 吹き出しの左右を測り、表示領域からはみ出す分だけ戻す。 */
const useBubblePosition = (isOpen: boolean, bubble: HTMLElement | undefined): void => {
  useLayoutEffect(() => {
    if (!isOpen || bubble === undefined) {
      return;
    }

    const align = (): void => {
      bubble.style.removeProperty("--tip-shift");
      const { left, right } = bubble.getBoundingClientRect();
      const viewportWidth = document.documentElement.clientWidth;
      const shift = Math.max(0, -left) - Math.max(0, right - viewportWidth);
      bubble.style.setProperty("--tip-shift", `${String(shift)}px`);
    };

    align();
    window.addEventListener("resize", align);
    return (): void => window.removeEventListener("resize", align);
  }, [isOpen, bubble]);
};

interface MouseHover {
  readonly onPointerEnter: (event: PointerEvent<HTMLElement>) => void;
  readonly onPointerLeave: (event: PointerEvent<HTMLElement>) => void;
}

/** マウスだけ、乗せると開いて離すと閉じる。タッチは押したとき（click）に開く。 */
const mouseHover = (setOpen: (isOpen: boolean) => void): MouseHover => ({
  onPointerEnter: (event: PointerEvent<HTMLElement>): void => {
    if (event.pointerType === "mouse") {
      setOpen(true);
    }
  },
  onPointerLeave: (event: PointerEvent<HTMLElement>): void => {
    if (event.pointerType === "mouse") {
      setOpen(false);
    }
  },
});

interface TipAnchorProps {
  readonly className: "ps-tip" | "ps-term";
  readonly tip: string;
  readonly label?: string | undefined;
  readonly children: ReactNode;
}

/**
 * マウスを乗せる・キーボードで選ぶ・押す（タップ）のどれでも説明を出す。
 * Esc、外側を押す、フォーカスが外れる、マウスが離れると閉じる。吹き出しの上にマウスを移しても消えない。
 */
const TipAnchor = ({ className, tip, label, children }: TipAnchorProps): ReactElement => {
  const tipId = useId();
  const [isOpen, setOpen] = useState(false);
  const [anchor, setAnchor] = useState<HTMLSpanElement | null>();
  const [bubble, setBubble] = useState<HTMLSpanElement | null>();
  const show = (): void => setOpen(true);
  const hide = (): void => setOpen(false);
  useDismiss(isOpen, anchor ?? undefined, setOpen);
  useBubblePosition(isOpen, bubble ?? undefined);
  const hover = mouseHover(setOpen);
  return (
    <span
      className="ps-tip-anchor"
      onPointerEnter={hover.onPointerEnter}
      onPointerLeave={hover.onPointerLeave}
      ref={setAnchor}
    >
      <button
        aria-describedby={tipId}
        aria-label={label}
        className={className}
        onBlur={hide}
        onClick={show}
        onFocus={show}
        type="button"
      >
        {children}
      </button>
      <span className="ps-tip__bubble" hidden={!isOpen} id={tipId} ref={setBubble} role="tooltip">
        {tip}
      </span>
    </span>
  );
};

export interface InfoTipProps {
  /** 何についての説明か（読み上げ用、例: 公開名とは）。 */
  readonly label: string;
  /** 2行に収まる説明。 */
  readonly tip: string;
}

/** 見出しや欄の横の (i)。 */
export const InfoTip = ({ label, tip }: InfoTipProps): ReactElement => (
  <TipAnchor className="ps-tip" label={label} tip={tip}>
    <Icon icon={Info} size="small" />
  </TipAnchor>
);

export interface TermProps {
  /** 本文の中の用語（例: 公開名）。 */
  readonly children: string;
  readonly tip: string;
}

/** 本文の中の用語に点線を付け、説明を出す。 */
export const Term = ({ children, tip }: TermProps): ReactElement => (
  <TipAnchor className="ps-term" tip={tip}>
    {children}
  </TipAnchor>
);
