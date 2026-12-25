<script lang="ts" setup>
import BaseMultiSelect from '~/components/ui/base/base-multi-select.vue';
import GroupChip from '~/components/ui/group-chip.vue';
import UserChip from '~/components/ui/user-chip.vue';
import { useGroups, useUsers } from '~/composables/type-fetch/anke-to/client';
import type { UserSpecifier } from './type';

const props = defineProps<{
  allowAllMentionGroup?: boolean;
  label: string;
}>();
const userSpecifier = defineModel<UserSpecifier>({ required: true });
const { data: users } = useUsers();
const { data: groups } = useGroups();

const userOptions = computed(() =>
  (users.value ?? [])
    .filter((user) => !user.is_bot && user.name !== ALL_MENTION_USER)
    .map(({ name, display_name }) => {
      const displayName = display_name?.trim();
      return {
        label: name,
        value: name,
        displayName: displayName?.toLowerCase() === name.toLowerCase() ? undefined : displayName,
      };
    })
    .sort((a, b) => a.label.localeCompare(b.label)),
);
const groupOptions = computed(() => {
  const options = (groups.value ?? []).map((group) => ({ label: group.name, value: group.id }));
  if (props.allowAllMentionGroup) options.push({ label: ALL_MENTION_USER, value: ALL_MENTION_USER });
  return options.sort((a, b) => a.label.localeCompare(b.label));
});

const failedAvatars = reactive(new Set<string>());
</script>

<template>
  <BaseMultiSelect
    v-model="userSpecifier.users"
    :options="userOptions"
    placeholder="ID・表示名で検索"
    :label="`${props.label}のユーザー`"
  >
    <template #leading><Icon name="mdi:account-outline" size="20px" /></template>
    <template #chip="{ label: username }">
      <UserChip :username="username" class="selected-chip">
        <Icon name="mdi:close" size="14px" aria-hidden="true" />
      </UserChip>
    </template>
    <template #avatar="{ option }">
      <img
        v-if="!failedAvatars.has(option.value)"
        class="user-icon"
        :src="getUserAvatarUrl(option.value)"
        width="28"
        height="28"
        loading="lazy"
        decoding="async"
        alt=""
        @error="failedAvatars.add(option.value)"
      />
      <Icon v-else name="mdi:account" size="28px" class="user-icon" aria-hidden="true" />
    </template>
  </BaseMultiSelect>
  <BaseMultiSelect
    v-model="userSpecifier.groups"
    :options="groupOptions"
    placeholder="グループ名で検索"
    :label="`${props.label}のグループ`"
  >
    <template #leading><Icon name="mdi:account-group-outline" size="20px" /></template>
    <template #chip="{ label: groupName }">
      <GroupChip :name="groupName" class="selected-chip">
        <Icon name="mdi:close" size="14px" aria-hidden="true" />
      </GroupChip>
    </template>
    <template #avatar><Icon name="mdi:account-group" size="22px" class="group-icon" aria-hidden="true" /></template>
  </BaseMultiSelect>
</template>

<style scoped>
.selected-chip {
  max-width: 100%;
  padding-inline-end: 6px;
}

.selected-chip:hover {
  background-color: var(--app-surface-200);
}

.selected-chip :deep(.user-chip-name),
.selected-chip :deep(.group-chip-name) {
  overflow: hidden;
  text-overflow: ellipsis;
}

.selected-chip :deep(img),
.selected-chip :deep(svg) {
  flex: none;
}

.user-icon {
  flex: none;
  object-fit: cover;
  border-radius: 50%;
}

.group-icon {
  flex: none;
  color: var(--app-text-muted);
}
</style>
