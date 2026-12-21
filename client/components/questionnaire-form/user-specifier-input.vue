<script lang="ts" setup>
import { useGroups, useUsers } from '~/composables/type-fetch/anke-to/client';
import MultiSelectInput from './multi-select-input.vue';
import type { UserSpecifier } from './type';

const props = defineProps<{
  allowAllMentionGroup?: boolean;
  /** 「対象者」など、選ぶ欄の名前。読み上げで対象者と管理者の欄を区別できるようにする */
  label: string;
}>();

const userSpecifier = defineModel<UserSpecifier>({ required: true });

const { data: users } = useUsers();
const userIds = computed(() =>
  users.value
    ?.filter((user) => !user.is_bot && user.name !== ALL_MENTION_USER)
    .map((user) => ({ label: user.name, value: user.name, id: user.id }))
    .toSorted((a, b) => a.label.localeCompare(b.label)),
);

const { data: groups } = useGroups();
const failedAvatars = ref<ReadonlySet<string>>(new Set());
const markAvatarFailed = (username: string) => {
  failedAvatars.value = new Set([...failedAvatars.value, username]);
};
const groupIds = computed(() =>
  groups.value
    ?.map((group) => ({ label: group.name, value: group.id }))
    .concat(props.allowAllMentionGroup ? [{ label: ALL_MENTION_USER, value: ALL_MENTION_USER }] : [])
    .toSorted((a, b) => a.label.localeCompare(b.label)),
);
</script>

<template>
  <div class="multi-select-input-container">
    <MultiSelectInput
      v-model="userSpecifier.users"
      :options="userIds ?? []"
      placeholder="ユーザーを選択"
      :aria-label="`${props.label}のユーザー`"
      class="multi-select-input"
    >
      <template #option="{ option }">
        <div class="user-option">
          <img
            v-if="!failedAvatars.has(option.value)"
            :src="getUserAvatarUrl(option.value)"
            width="24"
            height="24"
            loading="lazy"
            decoding="async"
            alt=""
            @error="markAvatarFailed(option.value)"
          />
          <Icon v-else name="mdi:account" size="24px" class="user-icon" aria-hidden="true" />
          <div>{{ option.label }}</div>
        </div>
      </template>
    </MultiSelectInput>
    <MultiSelectInput
      v-model="userSpecifier.groups"
      :options="groupIds ?? []"
      placeholder="グループを選択"
      :aria-label="`${props.label}のグループ`"
      class="multi-select-input"
    />
  </div>
</template>

<style lang="scss" scoped>
.multi-select-input-container {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.multi-select-input {
  min-width: 0;
}

.user-option {
  display: flex;
  align-items: center;
  gap: 8px;
}

.user-icon {
  width: 24px;
  height: 24px;
}
</style>
