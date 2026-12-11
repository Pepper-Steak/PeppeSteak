export interface MockResponse {
  readonly body: string;
  readonly contentType: string;
  readonly headers: Readonly<Record<string, string>>;
  readonly status: number;
}

export interface Tally {
  /** 契約に無い要求。画面が使った API の抜けを示す。 */
  readonly unmatched: string[];
  readonly used: Set<string>;
  answered: number;
  pending: number;
}
