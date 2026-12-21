import { useUsers } from '~/composables/type-fetch/anke-to/client';

export const useTraqId = () => {
  const { data: users } = useUsers();
  const byName = computed(() => new Map(users.value?.map(({ name, id }) => [name, id])));
  const byId = computed(() => new Map(users.value?.map(({ name, id }) => [id, name])));

  return {
    getUserIDFromTraqID: (traqID: string) => byName.value.get(traqID),
    getTraqIDFromUserID: (userID: string) => byId.value.get(userID),
  };
};
