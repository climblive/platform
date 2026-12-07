-- +goose Up
ALTER TABLE `problem`
    ADD COLUMN `label` VARCHAR(6) NULL AFTER `number`;

UPDATE `problem` SET `label` = CAST(`number` AS CHAR);

ALTER TABLE `problem`
    DROP INDEX `index3`,
    DROP COLUMN `number`,
    MODIFY COLUMN `label` VARCHAR(6) NOT NULL,
    ADD UNIQUE INDEX `label_contest_unique` (`label` ASC, `contest_id` ASC);

-- +goose Down
ALTER TABLE `problem`
    ADD COLUMN `number` INT NULL AFTER `contest_id`;

UPDATE `problem` SET `number` = `id`;

ALTER TABLE `problem`
    DROP INDEX `label_contest_unique`,
    DROP COLUMN `label`,
    MODIFY COLUMN `number` INT NOT NULL,
    ADD UNIQUE INDEX `index3` (`number` ASC, `contest_id` ASC);
