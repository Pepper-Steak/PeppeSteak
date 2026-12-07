const minimumOwners = 2;

/** メニューに持ち主の切り替えを出せるか。 */
export const canSwitchOwner = (ownerCount: number): boolean => ownerCount >= minimumOwners;
