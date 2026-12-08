-- +goose Up
ALTER TABLE `raffle` DROP FOREIGN KEY `fk_raffle_1`;
ALTER TABLE `raffle`
  ADD CONSTRAINT `fk_raffle_1` FOREIGN KEY (`contest_id`, `organizer_id`)
    REFERENCES `contest` (`id`, `organizer_id`) ON DELETE NO ACTION ON UPDATE NO ACTION;

ALTER TABLE `raffle_winner`
  ALTER COLUMN `timestamp` SET DEFAULT CURRENT_TIMESTAMP,
  DROP FOREIGN KEY `fk_raffle_winner_1`,
  DROP FOREIGN KEY `fk_raffle_winner_2`;
ALTER TABLE `raffle_winner`
  ADD CONSTRAINT `fk_raffle_winner_1` FOREIGN KEY (`raffle_id`, `organizer_id`)
    REFERENCES `raffle` (`id`, `organizer_id`) ON DELETE NO ACTION ON UPDATE NO ACTION,
  ADD CONSTRAINT `fk_raffle_winner_2` FOREIGN KEY (`contender_id`, `organizer_id`)
    REFERENCES `contender` (`id`, `organizer_id`) ON DELETE NO ACTION ON UPDATE NO ACTION;

-- +goose Down
ALTER TABLE `raffle_winner`
  ALTER COLUMN `timestamp` DROP DEFAULT,
  DROP FOREIGN KEY `fk_raffle_winner_1`,
  DROP FOREIGN KEY `fk_raffle_winner_2`;
ALTER TABLE `raffle_winner`
  ADD CONSTRAINT `fk_raffle_winner_1` FOREIGN KEY (`raffle_id`, `organizer_id`)
    REFERENCES `raffle` (`id`, `organizer_id`) ON DELETE RESTRICT ON UPDATE RESTRICT,
  ADD CONSTRAINT `fk_raffle_winner_2` FOREIGN KEY (`contender_id`, `organizer_id`)
    REFERENCES `contender` (`id`, `organizer_id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `raffle` DROP FOREIGN KEY `fk_raffle_1`;
ALTER TABLE `raffle`
  ADD CONSTRAINT `fk_raffle_1` FOREIGN KEY (`contest_id`, `organizer_id`)
    REFERENCES `contest` (`id`, `organizer_id`) ON DELETE RESTRICT ON UPDATE RESTRICT;
