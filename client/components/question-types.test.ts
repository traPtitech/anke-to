// @vitest-environment nuxt
import { mountSuspended } from '@nuxt/test-utils/runtime';
import { describe, expect, it } from 'vitest';
import type { Component } from 'vue';
import FormControl from '~/components/questionnaire-form/form-control.vue';
import MultipleChoiceInput from '~/components/questionnaire-form/form-control-element/multiple-choice-input.vue';
import NumberInput from '~/components/questionnaire-form/form-control-element/number-input.vue';
import ScaleInput from '~/components/questionnaire-form/form-control-element/scale-input.vue';
import SingleChoiceInput from '~/components/questionnaire-form/form-control-element/single-choice-input.vue';
import TextInput from '~/components/questionnaire-form/form-control-element/text-input.vue';
import TextLongInput from '~/components/questionnaire-form/form-control-element/text-long-input.vue';
import { addQuestion } from '~/components/questionnaire-form/store';
import type { QuestionnaireFormSettings } from '~/components/questionnaire-form/type';
import { useQuestionnaireResponseExport } from '~/components/questionnaire-result/composables/use-questionnaire-response-export';
import { useQuestionnaireResult } from '~/components/questionnaire-result/composables/use-questionnaire-result';
import QuestionResultView from '~/components/questionnaire-result/question-result.vue';
import MultipleChoiceResult from '~/components/questionnaire-result/questionnaire-result-element/multiple-choice-result.vue';
import NumberResult from '~/components/questionnaire-result/questionnaire-result-element/number-result.vue';
import ScaleResult from '~/components/questionnaire-result/questionnaire-result-element/scale-result.vue';
import SingleChoiceResult from '~/components/questionnaire-result/questionnaire-result-element/single-choice-result.vue';
import TextLongResult from '~/components/questionnaire-result/questionnaire-result-element/text-long-result.vue';
import TextResult from '~/components/questionnaire-result/questionnaire-result-element/text-result.vue';
import { buildQuestionElements, toNewResponseBody } from '~/components/ui/question-element/answers';
import { checkQuestionFilled } from '~/components/ui/question-element/composables';
import QuestionElementMultipleChoice from '~/components/ui/question-element/question-element-multiple-choice.vue';
import QuestionElementNumber from '~/components/ui/question-element/question-element-number.vue';
import QuestionElementScale from '~/components/ui/question-element/question-element-scale.vue';
import QuestionElementSingleChoice from '~/components/ui/question-element/question-element-single-choice.vue';
import QuestionElementTextLong from '~/components/ui/question-element/question-element-text-long.vue';
import QuestionElementText from '~/components/ui/question-element/question-element-text.vue';
import QuestionElementView from '~/components/ui/question-element/question-element.vue';
import { questionTypes, type QuestionType } from '~/models/question';
import {
  sampleQuestionnaire,
  sampleQuestionsOfAllTypes,
  sampleResponse,
  sampleResponseBodiesOfAllTypes,
} from '~/test/fixtures';

// 設問タイプを足したら、作成・回答・集計のそれぞれで専用の部品を用意して、ここに書き足す
const editors = {
  Text: TextInput,
  TextLong: TextLongInput,
  Number: NumberInput,
  SingleChoice: SingleChoiceInput,
  MultipleChoice: MultipleChoiceInput,
  Scale: ScaleInput,
} satisfies Record<QuestionType, Component>;

const answerInputs = {
  Text: QuestionElementText,
  TextLong: QuestionElementTextLong,
  Number: QuestionElementNumber,
  SingleChoice: QuestionElementSingleChoice,
  MultipleChoice: QuestionElementMultipleChoice,
  Scale: QuestionElementScale,
} satisfies Record<QuestionType, Component>;

const resultViews = {
  Text: TextResult,
  TextLong: TextLongResult,
  Number: NumberResult,
  SingleChoice: SingleChoiceResult,
  MultipleChoice: MultipleChoiceResult,
  Scale: ScaleResult,
} satisfies Record<QuestionType, Component>;

const markdownRenderer = {
  isReadyFor: () => false,
  initialize: async () => undefined,
  render: (content: string) => ({ html: content, messageIds: [], fileIds: [] }),
};
const global = { stubs: { Icon: true, MarkdownBlock: true }, provide: { markdownRenderer } };

const questionnaire = sampleQuestionnaire({ questions: sampleQuestionsOfAllTypes() });
const response = sampleResponse({ is_draft: false, body: sampleResponseBodiesOfAllTypes() });

const emptyForm = (): QuestionnaireFormSettings => ({
  title: '',
  description: '',
  response_viewable_by: 'anyone',
  is_anonymous: false,
  is_duplicate_answer_allowed: false,
  target: { users: [], groups: [] },
  admin: { users: [], groups: [] },
  questions: [],
  is_published: false,
});

describe.each(questionTypes.map((type, index) => ({ type, index })))('$type', ({ type, index }) => {
  it('作成画面で追加すると専用の設定欄を出す', async () => {
    const form = emptyForm();
    addQuestion(form, type);
    expect(form.questions[0]?.question_type).toBe(type);

    const wrapper = await mountSuspended(FormControl, { props: { modelValue: form.questions[0]! }, global });
    expect(wrapper.findComponent(editors[type]).exists()).toBe(true);
  });

  it('回答画面で既存の回答を専用の入力欄に読み込み、同じ回答として送れる', async () => {
    const element = buildQuestionElements(questionnaire.questions, response)[index]!;
    expect(checkQuestionFilled(element)).toBe(true);
    expect(toNewResponseBody(element, element.question_id!)).toEqual(response.body[index]);

    const wrapper = await mountSuspended(QuestionElementView, { props: { modelValue: element, mode: 'edit' }, global });
    expect(wrapper.findComponent(answerInputs[type]).exists()).toBe(true);
  });

  it('集計画面で専用の表示を出し、集計の出力に含める', async () => {
    const result = useQuestionnaireResult(questionnaire, [response]).results.value[index]!;
    expect(result.responses).toHaveLength(1);

    const wrapper = await mountSuspended(QuestionResultView, {
      props: { result, index: index + 1, total: questionTypes.length, isAnonymous: false, questionnaireId: 10 },
      global,
    });
    expect(wrapper.findComponent(resultViews[type]).exists()).toBe(true);

    const { createPreviewText } = useQuestionnaireResponseExport({ questionnaire, responses: [response] });
    const { summary } = JSON.parse(createPreviewText({ target: 'summary', format: 'json' }));
    expect(summary.questions[index]).toMatchObject({ question_type: type, response_count: 1 });
  });
});
