export const examples = [
  {
    title: 'Review',
    toml: `[roles.review]
preferences = [
  { model = "primary/reasoner", effort = "xhigh" },
  { model = "local/reviewer" },
]`,
    note: 'Try primary/reasoner first, then local/reviewer.',
  },
  {
    title: 'Implementation',
    toml: `[roles.implementation]
preferences = [
  { model = "primary/reasoner", effort = "medium" },
]`,
    note: 'Use medium effort for a scoped change.',
  },
  {
    title: 'Testing',
    toml: `[roles.testing]
preferences = [
  { model = "local/tester" },
]`,
    note: 'Let the client choose the effort for local/tester.',
  },
];
