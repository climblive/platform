-- +goose Up
ALTER TABLE `raffle_winner`
  ALTER COLUMN `timestamp` SET DEFAULT CURRENT_TIMESTAMP;

-- +goose Down
ALTER TABLE `raffle_winner`
  ALTER COLUMN `timestamp` DROP DEFAULT;
