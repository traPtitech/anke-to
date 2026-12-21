import { fetchQuestionnaireResponses } from '~/composables/type-fetch/anke-to/client';

/**
 * 回答が自分のものかを調べる。匿名回答では回答者が返らないため、
 * アンケートの「自分の回答」一覧に含まれるかで判断する (サーバーも回答者本人にしか編集を許さない)。
 * data は調べ終わるまで undefined、アンケートが分からない間は null。
 */
export const useIsMyResponse = (responseId: number, questionnaireId: MaybeRefOrGetter<number | undefined>) =>
  useAsyncData(
    `/responses/${responseId}/is-mine`,
    async () => {
      const id = toValue(questionnaireId);
      if (id === undefined) return null;
      const mine = await fetchQuestionnaireResponses(id, { onlyMyResponse: true });
      return mine.some((response) => response.response_id === responseId);
    },
    { watch: [() => toValue(questionnaireId)] },
  );
