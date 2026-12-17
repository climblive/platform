-- +goose Up
ALTER TABLE `tick` DROP FOREIGN KEY `fk_tick_2`;
ALTER TABLE `raffle_winner` DROP FOREIGN KEY `fk_raffle_winner_2`;
ALTER TABLE `result` DROP FOREIGN KEY `fk_result_1`;

RENAME TABLE `contender` TO `competitor`;
ALTER TABLE `competitor`
  DROP FOREIGN KEY `fk_contender_1`,
  DROP FOREIGN KEY `fk_contender_2`,
  RENAME INDEX `fk_contender_1_idx` TO `fk_competitor_1_idx`,
  RENAME INDEX `fk_contender_2_idx` TO `fk_competitor_2_idx`,
  ADD CONSTRAINT `fk_competitor_1` FOREIGN KEY (`class_id`, `competition_id`) REFERENCES `comp_class` (`id`, `competition_id`) ON DELETE RESTRICT ON UPDATE RESTRICT,
  ADD CONSTRAINT `fk_competitor_2` FOREIGN KEY (`competition_id`, `organizer_id`) REFERENCES `competition` (`id`, `organizer_id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `tick`
  CHANGE COLUMN `contender_id` `competitor_id` INT NOT NULL,
  ADD CONSTRAINT `fk_tick_2` FOREIGN KEY (`competitor_id`, `organizer_id`, `competition_id`) REFERENCES `competitor` (`id`, `organizer_id`, `competition_id`) ON DELETE RESTRICT ON UPDATE RESTRICT;
ALTER TABLE `raffle_winner`
  CHANGE COLUMN `contender_id` `competitor_id` INT NOT NULL,
  ADD CONSTRAINT `fk_raffle_winner_2` FOREIGN KEY (`competitor_id`, `organizer_id`) REFERENCES `competitor` (`id`, `organizer_id`) ON DELETE RESTRICT ON UPDATE RESTRICT;
ALTER TABLE `result`
  CHANGE COLUMN `contender_id` `competitor_id` INT NOT NULL,
  ADD CONSTRAINT `fk_result_1` FOREIGN KEY (`competitor_id`) REFERENCES `competitor` (`id`) ON DELETE CASCADE ON UPDATE CASCADE;

-- +goose Down
ALTER TABLE `tick` DROP FOREIGN KEY `fk_tick_2`;
ALTER TABLE `raffle_winner` DROP FOREIGN KEY `fk_raffle_winner_2`;
ALTER TABLE `result` DROP FOREIGN KEY `fk_result_1`;

RENAME TABLE `competitor` TO `contender`;
ALTER TABLE `contender`
  DROP FOREIGN KEY `fk_competitor_1`,
  DROP FOREIGN KEY `fk_competitor_2`,
  RENAME INDEX `fk_competitor_1_idx` TO `fk_contender_1_idx`,
  RENAME INDEX `fk_competitor_2_idx` TO `fk_contender_2_idx`,
  ADD CONSTRAINT `fk_contender_1` FOREIGN KEY (`class_id`, `competition_id`) REFERENCES `comp_class` (`id`, `competition_id`) ON DELETE RESTRICT ON UPDATE RESTRICT,
  ADD CONSTRAINT `fk_contender_2` FOREIGN KEY (`competition_id`, `organizer_id`) REFERENCES `competition` (`id`, `organizer_id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

ALTER TABLE `tick`
  CHANGE COLUMN `competitor_id` `contender_id` INT NOT NULL,
  ADD CONSTRAINT `fk_tick_2` FOREIGN KEY (`contender_id`, `organizer_id`, `competition_id`) REFERENCES `contender` (`id`, `organizer_id`, `competition_id`) ON DELETE RESTRICT ON UPDATE RESTRICT;
ALTER TABLE `raffle_winner`
  CHANGE COLUMN `competitor_id` `contender_id` INT NOT NULL,
  ADD CONSTRAINT `fk_raffle_winner_2` FOREIGN KEY (`contender_id`, `organizer_id`) REFERENCES `contender` (`id`, `organizer_id`) ON DELETE RESTRICT ON UPDATE RESTRICT;
ALTER TABLE `result`
  CHANGE COLUMN `competitor_id` `contender_id` INT NOT NULL,
  ADD CONSTRAINT `fk_result_1` FOREIGN KEY (`contender_id`) REFERENCES `contender` (`id`) ON DELETE CASCADE ON UPDATE CASCADE;
