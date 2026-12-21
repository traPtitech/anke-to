package controller

import (
	"context"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/google/uuid"
	"github.com/traPtitech/anke-to/openapi"
	"github.com/traPtitech/anke-to/traq"
	gotraq "github.com/traPtitech/go-traq"
)

func rollOutUsersAndGroups(ctx context.Context, client *traq.APIClient, users []string, groups []uuid.UUID) ([]string, error) {
	userSet := mapset.NewSet(users...)
	if len(groups) == 0 {
		return userSet.ToSlice(), nil
	}

	if client == nil {
		client = traq.NewTraqAPIClient()
	}

	var userTraqIDByUUID map[string]string
	if traqUsers, err := client.GetUsers(ctx); err == nil {
		userTraqIDByUUID = make(map[string]string, len(traqUsers))
		for _, u := range traqUsers {
			userTraqIDByUUID[u.Id] = u.Name
		}
	}

	var membersByGroupID map[string][]gotraq.UserGroupMember
	if allGroups, err := client.GetGroups(ctx); err == nil {
		membersByGroupID = make(map[string][]gotraq.UserGroupMember, len(allGroups))
		for _, g := range allGroups {
			membersByGroupID[g.Id] = g.Members
		}
	}

	for _, group := range groups {
		members, ok := membersByGroupID[group.String()]
		if !ok {
			var err error
			members, err = client.GetGroupMembers(ctx, group.String())
			if err != nil {
				return nil, err
			}
		}
		for _, member := range members {
			if name, ok := userTraqIDByUUID[member.Id]; ok {
				userSet.Add(name)
				continue
			}
			memberTraqID, err := client.GetUserTraqID(ctx, member.Id)
			if err != nil {
				return nil, err
			}
			userSet.Add(memberTraqID)
		}
	}
	return userSet.ToSlice(), nil
}

func uuid2GroupNames(ctx context.Context, client *traq.APIClient, groups []uuid.UUID) ([]string, error) {
	if len(groups) == 0 {
		return []string{}, nil
	}

	if client == nil {
		client = traq.NewTraqAPIClient()
	}

	var groupNameByID map[string]string
	if allGroups, err := client.GetGroups(ctx); err == nil {
		groupNameByID = make(map[string]string, len(allGroups))
		for _, g := range allGroups {
			groupNameByID[g.Id] = g.Name
		}
	}

	groupNames := make([]string, 0, len(groups))
	for _, group := range groups {
		if name, ok := groupNameByID[group.String()]; ok {
			groupNames = append(groupNames, name)
			continue
		}
		groupName, err := client.GetGroupName(ctx, group.String())
		if err != nil {
			return nil, err
		}
		groupNames = append(groupNames, groupName)
	}
	return groupNames, nil
}

// uniqueInOrder 最初に現れた順を保ったまま重複を取り除いた新しいスライスを返す。nil は nil のまま返す
func uniqueInOrder[T comparable](values []T) []T {
	if values == nil {
		return nil
	}
	seen := make(map[T]struct{}, len(values))
	unique := make([]T, 0, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		unique = append(unique, value)
	}
	return unique
}

// uniqueUsersAndGroups ユーザー・グループの指定から重複を取り除く。
// 同じユーザー・グループを複数回指定されても、主キーの重複で保存に失敗しないようにする
func uniqueUsersAndGroups(usersAndGroups openapi.UsersAndGroups) openapi.UsersAndGroups {
	return openapi.UsersAndGroups{
		Users:  uniqueInOrder(usersAndGroups.Users),
		Groups: uniqueInOrder(usersAndGroups.Groups),
	}
}
