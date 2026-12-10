import {
  type ActionNotice,
  type RankedAction,
  rankActions,
} from "../../domain/operation/actionPriority.ts";

type LenderAction = ActionNotice;

const prioritizeActions = (items: readonly LenderAction[]): readonly RankedAction[] =>
  rankActions(items);

export { type LenderAction, prioritizeActions };
