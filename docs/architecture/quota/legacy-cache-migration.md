# Legacy quota cache migration

Snapshots without a verifiable `AccountScope` are legacy observations. The
scoped cache API quarantines them logically by returning `UNKNOWN`; it does not
delete the original `usage.json` or `quota.json`. Automatic migration is only
safe after an exact provider, profile and authenticated identity match, followed
by a fresh scoped observation.

Codex rollout observations saved before measured-evidence confidence was
recorded are also ambiguous: the old decoder could infer duration from slot
position or turn an omitted percentage into zero used. They are excluded from
current capacity decisions without deleting history. A fresh measured rollout
or official read can replace them; an absent percentage remains unmeasured.

Current decoders mark every observed Codex window: `HIGH` when all percentages
are measured, `MEDIUM` when only some are and `LOW` when none are. Only a
snapshot with no marker or an explicit `UNKNOWN` is treated as the legacy
ambiguous shape, so a current partial observation keeps routing on the windows
it did measure. An official rate-limit window without `windowDurationMins` is
normalized to the canonical `unknown` kind and cannot authorize automatic
selection.

A durable record that carries an account ID but no identity version predates
versioning. Reading or recovering the scope assigns the stable version 1, which
makes the root verifiable without pretending an identity switch occurred, so
interactive reads keep their scoped cache.
