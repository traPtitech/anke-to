import type { QuestionType } from '~/models/question';

/** 作成画面での設問タイプの呼び名 (入力部品の見た目に合わせる) */
export const questionTypeEditorLabels = {
  Text: '1行テキスト',
  TextLong: '長文テキスト',
  Number: '数値',
  SingleChoice: 'ラジオボタン',
  MultipleChoice: 'チェックボックス',
  Scale: '目盛り',
} satisfies Record<QuestionType, string>;
