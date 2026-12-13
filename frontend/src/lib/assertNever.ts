/**
 * switch で union のすべての値を扱ったことを型で確かめる。
 * 値を足したのに分岐を足していなければ型検査で失敗し、実行時に来た場合は想定外の値として失敗する。
 */
const assertNever = (value: never, subject: string): never => {
  throw new Error(`未対応の${subject}です: ${JSON.stringify(value)}`);
};

export { assertNever };
