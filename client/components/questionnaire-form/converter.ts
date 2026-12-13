import type { QuestionnaireFormSettings, UserSpecifier } from '~/components/questionnaire-form/type';
import type { PostQuestionnaireBody } from '~/composables/type-fetch/anke-to/client';

export const normalizeQuestionnaireTargetsForForm = (target: UserSpecifier): UserSpecifier => {
  const hasAllMention = target.users.includes(ALL_MENTION_USER);
  return {
    users: target.users.filter((user) => user !== ALL_MENTION_USER),
    groups:
      hasAllMention && !target.groups.includes(ALL_MENTION_USER)
        ? [...target.groups, ALL_MENTION_USER]
        : [...target.groups],
  };
};

export const convertToBody = (state: QuestionnaireFormSettings): PostQuestionnaireBody => ({
  ...state,
  target: {
    users: state.target.groups.includes(ALL_MENTION_USER)
      ? Array.from(new Set([...state.target.users, ALL_MENTION_USER]))
      : [...state.target.users],
    groups: state.target.groups.filter((groupId) => groupId !== ALL_MENTION_USER),
  },
  questions: state.questions.map((q) => ({
    ...q,
    // createId() で生成されたID を undefined に変換
    question_id: q.question_id >= 0 ? q.question_id : undefined,
  })),
});
