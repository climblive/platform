-- +goose Up
ALTER TABLE `competitor` DROP FOREIGN KEY `fk_competitor_1`;

RENAME TABLE `comp_class` TO `category`;
ALTER TABLE `category`
  DROP FOREIGN KEY `fk_comp_class_1`,
  RENAME INDEX `fk_comp_class_1_idx` TO `fk_category_1_idx`,
  ADD CONSTRAINT `fk_category_1` FOREIGN KEY (`competition_id`, `organizer_id`) REFERENCES `competition` (`id`, `organizer_id`) ON DELETE CASCADE ON UPDATE RESTRICT;

ALTER TABLE `competitor`
  CHANGE COLUMN `class_id` `category_id` INT NULL,
  ADD CONSTRAINT `fk_competitor_1` FOREIGN KEY (`category_id`, `competition_id`) REFERENCES `category` (`id`, `competition_id`) ON DELETE RESTRICT ON UPDATE RESTRICT;

-- +goose Down
ALTER TABLE `competitor` DROP FOREIGN KEY `fk_competitor_1`;

RENAME TABLE `category` TO `comp_class`;
ALTER TABLE `comp_class`
  DROP FOREIGN KEY `fk_category_1`,
  RENAME INDEX `fk_category_1_idx` TO `fk_comp_class_1_idx`,
  ADD CONSTRAINT `fk_comp_class_1` FOREIGN KEY (`competition_id`, `organizer_id`) REFERENCES `competition` (`id`, `organizer_id`) ON DELETE CASCADE ON UPDATE RESTRICT;

ALTER TABLE `competitor`
  CHANGE COLUMN `category_id` `class_id` INT NULL,
  ADD CONSTRAINT `fk_competitor_1` FOREIGN KEY (`class_id`, `competition_id`) REFERENCES `comp_class` (`id`, `competition_id`) ON DELETE RESTRICT ON UPDATE RESTRICT;
