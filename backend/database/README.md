# Competition UUID cutover

Migration 46 is an offline, forward-only migration. Stop every API instance and
take a database backup before starting the new API binary. The API runs Goose
before accepting requests; starting it applies the migration automatically.

The migration adds UUID columns, assigns one UUID to each existing competition,
backfills references, replaces the integer keys, and restores indexes and foreign
keys. It renames `contest` to `competition` and `contest_id` to `competition_id`.
Other resource IDs and registration codes are unchanged.

Duplication provenance (`duplicated_from`) is also converted, including references
to deleted originals. Copies of the same deleted original retain a shared UUID.

Deploy the matching frontend before reopening traffic. Numeric competition URLs
no longer work, and existing saved scorecard sessions require reauthentication.
MySQL DDL is not transactional: restoring the backup is the downgrade/recovery
procedure. The migration intentionally has no resume logic.

Rehearse on a restored production backup before the live cutover.
