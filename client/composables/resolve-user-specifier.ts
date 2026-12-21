export const useResolveUserSpecifier = (
  specifier: {
    users: string[];
    groups: string[];
  },
  actualUsers: string[],
) => {
  const { getGroupMembersFromGroupID, getGroupNameFromGroupID } = useTraqGroup();
  const { getTraqIDFromUserID } = useTraqId();
  const { allUserNames } = useAllUsers();

  const groups = computed(() => {
    const groups = specifier.groups.map((group) => {
      const name = getGroupNameFromGroupID(group);
      if (name === undefined) return undefined;

      const members = getGroupMembersFromGroupID(group);
      if (members === undefined) return undefined;

      const _membersNames = members.map((id) => getTraqIDFromUserID(id));
      const membersNames = excludeFalsy(_membersNames);

      return {
        name,
        members: membersNames,
      };
    });

    if (specifier.users.includes(ALL_MENTION_USER)) {
      groups.push({
        name: ALL_MENTION_USER,
        members: allUserNames.value,
      });
    }

    return excludeFalsy(groups);
  });

  const restUsers = computed(() => {
    if (specifier.users.includes(ALL_MENTION_USER)) return [];
    const members = new Set(groups.value.flatMap((group) => group.members));
    return actualUsers.filter((user) => !members.has(user));
  });

  return {
    restUsers,
    groups,
  };
};
