export interface AggregatedRespondent {
  name: string;
  responseId: number;
}

export interface AggregatedCountRow<K extends string | number> {
  key: K;
  count: number;
  countAndRate: string;
  respondents: AggregatedRespondent[] | undefined;
  respondentsText: string | undefined;
}

export interface ResponseItemBase {
  respondent: string;
  response_id: number;
}

// 表示文字列でソートすると "100件" が "2件" より先になるため、数値ソート用の count と表示用文字列を分離する
export const aggregateResponseCounts = <R extends ResponseItemBase, K extends string | number>(
  responses: readonly R[],
  getKeys: (response: R) => readonly K[],
  isAnonymous: boolean,
): AggregatedCountRow<K>[] => {
  const counts = new Map<K, number>();
  const matchedRespondents = new Map<K, AggregatedRespondent[]>();
  const total = responses.length;

  for (const res of responses) {
    const keys = getKeys(res);
    for (const key of keys) {
      counts.set(key, (counts.get(key) ?? 0) + 1);
      if (!isAnonymous) {
        let list = matchedRespondents.get(key);
        if (!list) {
          list = [];
          matchedRespondents.set(key, list);
        }
        list.push({
          name: res.respondent,
          responseId: res.response_id,
        });
      }
    }
  }

  return [...counts.entries()].map(([key, count]) => {
    const respondents = isAnonymous ? undefined : (matchedRespondents.get(key) ?? []);
    return {
      key,
      count,
      countAndRate: `${count}件 (${((count / total) * 100).toFixed(1)}%)`,
      respondents,
      respondentsText: respondents?.map((r) => `@${r.name}`).join(' '),
    };
  });
};
