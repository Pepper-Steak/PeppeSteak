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

type BubbleSide = "start" | "end";

/** 開いている間だけ、Esc と外側を押したときに閉じる。 */
const useDismiss = (
  open: boolean,
  anchor: HTMLElement | null,
  setOpen: (open: boolean) => void,
): void => {
  useEffect(() => {
    if (!open) {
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
  }, [open, anchor, setOpen]);
};

/** 右に収まらないときは、吹き出しを右端にそろえる。 */
const useBubbleSide = (
  open: boolean,
  anchor: HTMLElement | null,
  bubble: HTMLElement | null,
): BubbleSide => {
  const [side, setSide] = useState<BubbleSide>("start");
  useLayoutEffect(() => {
    if (!open || anchor === null || bubble === null) {
      return;
    }
    const fits =
      anchor.getBoundingClientRect().left + bubble.offsetWidth <=
      document.documentElement.clientWidth;
    if (fits) {
      setSide("start");
      return;
    }
    setSide("end");
  }, [open, anchor, bubble]);
  return side;
};

interface MouseHover {
  readonly onPointerEnter: (event: PointerEvent<HTMLElement>) => void;
  readonly onPointerLeave: (event: PointerEvent<HTMLElement>) => void;
}

/** マウスだけ、乗せると開いて離すと閉じる。タッチは押したとき（click）に開く。 */
const mouseHover = (setOpen: (open: boolean) => void): MouseHover => ({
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
  const [open, setOpen] = useState(false);
  const [anchor, setAnchor] = useState<HTMLSpanElement | null>(null);
  const [bubble, setBubble] = useState<HTMLSpanElement | null>(null);
  const show = (): void => setOpen(true);
  const hide = (): void => setOpen(false);
  useDismiss(open, anchor, setOpen);
  const side = useBubbleSide(open, anchor, bubble);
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
      <span
        className="ps-tip__bubble"
        data-side={side}
        hidden={!open}
        id={tipId}
        ref={setBubble}
        role="tooltip"
      >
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
