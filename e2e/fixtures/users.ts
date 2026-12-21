export const SCENARIO_USERS = ['alice', 'bob', 'carol', 'dave', 'cp20'] as const;
export type ScenarioUser = (typeof SCENARIO_USERS)[number];
