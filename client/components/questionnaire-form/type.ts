import type { components } from '~/composables/type-fetch/anke-to/openapi';
import type { QuestionSettingsOf, QuestionType } from '~/models/question';

export type UserSpecifier = components['schemas']['UsersAndGroups'];

export type QuestionSettingsBase = components['schemas']['QuestionBase'] & {
  /** 保存前の質問は createId() による負の仮 ID を持つ */
  question_id: number;
};

export type QuestionSettings<T extends QuestionType = QuestionType> = QuestionSettingsBase & QuestionSettingsOf<T>;

export type QuestionnaireFormSettings = Omit<components['schemas']['NewQuestionnaire'], 'questions'> & {
  questions: QuestionSettings[];
};
