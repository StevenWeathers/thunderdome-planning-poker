# Comment tables stay per domain

Retro item, retro action, storyboard story and check-in comments share one comment-thread module for their rules,
mentions, reactions and notifications, but each keeps its own comment and reaction tables. A single shared comments
table keyed by target type and ID was considered and rejected. It would lose the real foreign keys and
`ON DELETE CASCADE` to each parent (a retro, a story, a check-in), so deleting a parent would need hand-written
cleanup, and it would need a data migration of every existing comment. The module takes a description of the tables
for each domain instead.

Project work item comments keep their own storage entirely. Their tombstone deletes, authors that outlive deleted
users, imported comments, search text and watchers are a different design, and they share only mentions and
notifications with the module.
