<script lang="ts" setup>
import { useQuestionValidity, type QuestionElementMode, type QuestionElementSingleChoice } from './composables';
import QuestionAnswerChip from './question-answer-chip.vue';
import QuestionAnswerEmpty from './question-answer-empty.vue';
import QuestionAnswerView from './question-answer-view.vue';

const props = defineProps<{
  mode: QuestionElementMode;
}>();

const question = defineModel<QuestionElementSingleChoice>({ required: true });
const { valid } = useQuestionValidity(question.value);

const name = `question-element-single-choice-${useId()}`;
const optionIds = question.value.options.map(() => useId());

// 任意の設問では、選択中の選択肢をもう一度押すと解除する。
const canClear = (option: string) => !question.value.is_required && question.value.answer === option;

// click は change より先に発火するので、この時点の answer は押す前の値になっている
const handleClick = (option: string) => {
  if (!canClear(option)) return;
  // click の処理中に checked を外すとブラウザが change を発火して選択し直すので、終わってから解除する
  setTimeout(() => {
    question.value.answer = undefined;
  });
};

// 選択済みのラジオボタンでは Space を押しても click が発火しないブラウザがあるので、個別に扱う
const handleSpaceKeyup = (event: KeyboardEvent, option: string) => {
  if (!canClear(option)) return;
  event.preventDefault();
  question.value.answer = undefined;
};
</script>

<template>
  <QuestionAnswerView v-if="props.mode === 'view'">
    <QuestionAnswerChip v-for="option in question.options" :key="option" :selected="question.answer === option">
      {{ option }}
    </QuestionAnswerChip>
    <QuestionAnswerEmpty v-if="!question.answer" :break-before="question.options.length > 0" />
  </QuestionAnswerView>
  <div v-else class="question-element-single-choice-container">
    <div v-for="(option, i) in question.options" :key="i" class="question-element-single-choice-element">
      <RadioButton
        v-model="question.answer"
        :value="option"
        :name="name"
        :input-id="optionIds[i]"
        :aria-required="question.is_required"
        :input-props="{ required: question.is_required }"
        :pt="{ hiddenInput: { required: question.is_required } }"
        :class="{ 'p-invalid': !valid }"
        @click="handleClick(option)"
        @keyup.space="handleSpaceKeyup($event, option)"
      />
      <label :for="optionIds[i]" class="question-element-single-choice-label">
        {{ option }}
      </label>
    </div>
  </div>
</template>

<style lang="scss" scoped>
.question-element-single-choice-container {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.question-element-single-choice-element {
  display: flex;
  flex-direction: row;
  align-items: center;
}

.question-element-single-choice-label {
  padding-left: 8px;
}
</style>
