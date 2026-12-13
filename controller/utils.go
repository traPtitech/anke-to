package controller

import (
	"context"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/google/uuid"
	"github.com/traPtitech/anke-to/traq"
)

func rollOutUsersAndGroups(users []string, groups []uuid.UUID) ([]string, error) {
	ctx := context.Background()
	client := traq.NewTraqAPIClient()
	userSet := mapset.NewSet[string]()
	for _, user := range users {
		userSet.Add(user)
	}
	for _, group := range groups {
		members, err := client.GetGroupMembers(ctx, group.String())
		if err != nil {
			return nil, err
		}
		for _, member := range members {
			memberTraqID, err := client.GetUserTraqID(ctx, member.Id)
			if err != nil {
				return nil, err
			}
			userSet.Add(memberTraqID)
		}
	}
	return userSet.ToSlice(), nil
}

func uuid2GroupNames(groups []uuid.UUID) ([]string, error) {
	ctx := context.Background()
	client := traq.NewTraqAPIClient()
	groupNames := []string{}
	for _, group := range groups {
		groupName, err := client.GetGroupName(ctx, group.String())
		if err != nil {
			return nil, err
		}
		groupNames = append(groupNames, groupName)
	}
	return groupNames, nil
}
