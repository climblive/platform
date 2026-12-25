-- SQL schema exported from the MySQL Workbench model
-- Model: New Model    Version: 1.0

SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0;
SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0;
SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION';

-- -----------------------------------------------------
-- Schema climblive
-- -----------------------------------------------------

-- -----------------------------------------------------
-- Table `organizer`
-- -----------------------------------------------------
CREATE TABLE IF NOT EXISTS `organizer` (
  `id` INT NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(32) NOT NULL,
  PRIMARY KEY (`id`))
ENGINE = InnoDB
DEFAULT CHARACTER SET = utf8mb4
COLLATE = utf8mb4_unicode_ci;


-- -----------------------------------------------------
-- Table `user`
-- -----------------------------------------------------
CREATE TABLE IF NOT EXISTS `user` (
  `id` INT NOT NULL AUTO_INCREMENT,
  `username` VARCHAR(64) NOT NULL,
  `admin` TINYINT(1) NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`))
ENGINE = InnoDB
DEFAULT CHARACTER SET = utf8mb4
COLLATE = utf8mb4_unicode_ci;

CREATE UNIQUE INDEX `username_UNIQUE` ON `user` (`username` ASC);


-- -----------------------------------------------------
-- Table `competition`
-- -----------------------------------------------------
CREATE TABLE IF NOT EXISTS `competition` (
  `id` VARCHAR(36) NOT NULL,
  `organizer_id` INT NOT NULL,
  `archived_at` TIMESTAMP NULL DEFAULT NULL,
  `name` VARCHAR(64) NOT NULL,
  `description` TEXT NULL,
  `location` VARCHAR(1024) NULL DEFAULT NULL,
  `country` VARCHAR(2) NOT NULL DEFAULT 'AQ',
  `qualifying_problems` INT NOT NULL,
  `finalists` INT NOT NULL,
  `use_points` TINYINT(1) NOT NULL DEFAULT 1,
  `pooled_points` TINYINT(1) NOT NULL DEFAULT 0,
  `max_attempts` INT NOT NULL DEFAULT 0,
  `point_deduction` DOUBLE NOT NULL DEFAULT 0,
  `info` TEXT NULL,
  `grace_period` INT NOT NULL DEFAULT 15,
  `name_retention_time` INT NOT NULL DEFAULT 20160,
  `created` TIMESTAMP NOT NULL DEFAULT '1970-01-01 00:00:01',
  `created_by` INT NULL DEFAULT NULL,
  `duplicated_from` VARCHAR(36) NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_competition_created_by`
    FOREIGN KEY (`created_by`)
    REFERENCES `user` (`id`)
    ON DELETE RESTRICT
    ON UPDATE RESTRICT,
  CONSTRAINT `fk_competition_2`
    FOREIGN KEY (`organizer_id`)
    REFERENCES `organizer` (`id`)
    ON DELETE RESTRICT
    ON UPDATE RESTRICT)
ENGINE = InnoDB
DEFAULT CHARACTER SET = utf8mb4
COLLATE = utf8mb4_unicode_ci;

CREATE INDEX `fk_competition_2_idx` ON `competition` (`organizer_id` ASC);

CREATE INDEX `index5` ON `competition` (`id` ASC, `organizer_id` ASC);

CREATE INDEX `fk_competition_created_by_idx` ON `competition` (`created_by` ASC);

CREATE INDEX `ix_competition_archived_at` ON `competition` (`archived_at` ASC);


-- -----------------------------------------------------
-- Table `category`
-- -----------------------------------------------------
CREATE TABLE IF NOT EXISTS `category` (
  `id` INT NOT NULL AUTO_INCREMENT,
  `organizer_id` INT NOT NULL,
  `competition_id` VARCHAR(36) NOT NULL,
  `name` VARCHAR(45) NOT NULL,
  `description` VARCHAR(255) NULL,
  `time_begin` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `time_end` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_category_1`
    FOREIGN KEY (`competition_id` , `organizer_id`)
    REFERENCES `competition` (`id` , `organizer_id`)
    ON DELETE CASCADE
    ON UPDATE RESTRICT)
ENGINE = InnoDB
DEFAULT CHARACTER SET = utf8mb4
COLLATE = utf8mb4_unicode_ci;

CREATE INDEX `index3` ON `category` (`id` ASC, `competition_id` ASC);

CREATE INDEX `fk_category_1_idx` ON `category` (`competition_id` ASC, `organizer_id` ASC);


-- -----------------------------------------------------
-- Table `competitor`
-- -----------------------------------------------------
CREATE TABLE IF NOT EXISTS `competitor` (
  `id` INT NOT NULL AUTO_INCREMENT,
  `organizer_id` INT NOT NULL,
  `competition_id` VARCHAR(36) NOT NULL,
  `registration_code` VARCHAR(16) NOT NULL,
  `name` VARCHAR(64) NULL,
  `category_id` INT NULL,
  `entered` TIMESTAMP NULL DEFAULT NULL,
  `disqualified` TINYINT(1) NOT NULL DEFAULT 0,
  `withdrawn_from_finals` TINYINT(1) NOT NULL DEFAULT 0,
  `scrubbed_at` TIMESTAMP NULL DEFAULT NULL,
  `scrub_before` TIMESTAMP NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_competitor_1`
    FOREIGN KEY (`category_id` , `competition_id`)
    REFERENCES `category` (`id` , `competition_id`)
    ON DELETE RESTRICT
    ON UPDATE RESTRICT,
  CONSTRAINT `fk_competitor_2`
    FOREIGN KEY (`competition_id` , `organizer_id`)
    REFERENCES `competition` (`id` , `organizer_id`)
    ON DELETE RESTRICT
    ON UPDATE RESTRICT)
ENGINE = InnoDB
DEFAULT CHARACTER SET = utf8mb4
COLLATE = utf8mb4_unicode_ci;

CREATE INDEX `fk_competitor_1_idx` ON `competitor` (`category_id` ASC, `competition_id` ASC);

CREATE UNIQUE INDEX `registration_code_UNIQUE` ON `competitor` (`registration_code` ASC);

CREATE INDEX `fk_competitor_2_idx` ON `competitor` (`competition_id` ASC, `organizer_id` ASC);

CREATE INDEX `index5` ON `competitor` (`id` ASC, `organizer_id` ASC, `competition_id` ASC);

CREATE INDEX `index6` ON `competitor` (`scrubbed_at` ASC, `scrub_before` ASC);

CREATE UNIQUE INDEX `uq_competitor_competition` ON `competitor` (`id` ASC, `competition_id` ASC);

CREATE TABLE IF NOT EXISTS `ticket` (
  `id` INT NOT NULL AUTO_INCREMENT,
  `competition_id` VARCHAR(36) NOT NULL,
  `registration_code` VARCHAR(16) NOT NULL,
  `competitor_id` INT NULL,
  `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `claimed_at` TIMESTAMP NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE INDEX `uq_ticket_code` (`registration_code` ASC),
  UNIQUE INDEX `uq_ticket_competitor` (`competitor_id` ASC),
  INDEX `ix_ticket_competition` (`competition_id` ASC),
  INDEX `ix_ticket_competitor_scope` (`competitor_id` ASC, `competition_id` ASC),
  CONSTRAINT `fk_ticket_competition` FOREIGN KEY (`competition_id`) REFERENCES `competition` (`id`)
    ON DELETE RESTRICT ON UPDATE RESTRICT,
  CONSTRAINT `fk_ticket_competitor` FOREIGN KEY (`competitor_id`, `competition_id`) REFERENCES `competitor` (`id`, `competition_id`)
    ON DELETE CASCADE ON UPDATE RESTRICT)
ENGINE = InnoDB
DEFAULT CHARACTER SET = utf8mb4
COLLATE = utf8mb4_unicode_ci;


-- -----------------------------------------------------
-- Table `problem`
-- -----------------------------------------------------
CREATE TABLE IF NOT EXISTS `problem` (
  `id` INT NOT NULL AUTO_INCREMENT,
  `organizer_id` INT NOT NULL,
  `competition_id` VARCHAR(36) NOT NULL,
  `label` VARCHAR(6) NOT NULL,
  `hold_color_primary` VARCHAR(7) NOT NULL,
  `hold_color_secondary` VARCHAR(7) NULL DEFAULT NULL,
  `zone_1_enabled` TINYINT(1) NOT NULL DEFAULT 0,
  `zone_2_enabled` TINYINT(1) NOT NULL DEFAULT 0,
  `description` VARCHAR(1024) NULL DEFAULT NULL,
  `points_zone_1` INT NULL,
  `points_zone_2` INT NULL,
  `points_top` INT NOT NULL,
  `flash_bonus` INT NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_problem_1`
    FOREIGN KEY (`competition_id` , `organizer_id`)
    REFERENCES `competition` (`id` , `organizer_id`)
    ON DELETE RESTRICT
    ON UPDATE RESTRICT)
ENGINE = InnoDB
DEFAULT CHARACTER SET = utf8mb4
COLLATE = utf8mb4_unicode_ci;

CREATE INDEX `fk_problem_1_idx` ON `problem` (`competition_id` ASC, `organizer_id` ASC);

CREATE UNIQUE INDEX `label_competition_unique` ON `problem` (`label` ASC, `competition_id` ASC);

CREATE INDEX `index5` ON `problem` (`id` ASC, `organizer_id` ASC, `competition_id` ASC);


-- -----------------------------------------------------
-- Table `tick`
-- -----------------------------------------------------
CREATE TABLE IF NOT EXISTS `tick` (
  `id` INT NOT NULL AUTO_INCREMENT,
  `organizer_id` INT NOT NULL,
  `competition_id` VARCHAR(36) NOT NULL,
  `competitor_id` INT NOT NULL,
  `problem_id` INT NOT NULL,
  `timestamp` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `revision` INT UNSIGNED NOT NULL DEFAULT 1,
  `zone_1` TINYINT(1) NOT NULL DEFAULT 0,
  `attempts_zone_1` INT NOT NULL DEFAULT 0,
  `zone_2` TINYINT(1) NOT NULL DEFAULT 0,
  `attempts_zone_2` INT NOT NULL DEFAULT 0,
  `top` TINYINT(1) NOT NULL DEFAULT 0,
  `attempts_top` INT NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_tick_1`
    FOREIGN KEY (`problem_id` , `organizer_id` , `competition_id`)
    REFERENCES `problem` (`id` , `organizer_id` , `competition_id`)
    ON DELETE RESTRICT
    ON UPDATE RESTRICT,
  CONSTRAINT `fk_tick_2`
    FOREIGN KEY (`competitor_id` , `organizer_id` , `competition_id`)
    REFERENCES `competitor` (`id` , `organizer_id` , `competition_id`)
    ON DELETE RESTRICT
    ON UPDATE RESTRICT)
ENGINE = InnoDB
DEFAULT CHARACTER SET = utf8mb4
COLLATE = utf8mb4_unicode_ci;

CREATE INDEX `fk_tick_1_idx` ON `tick` (`problem_id` ASC, `organizer_id` ASC, `competition_id` ASC);

CREATE INDEX `fk_tick_2_idx` ON `tick` (`competitor_id` ASC, `organizer_id` ASC, `competition_id` ASC);

CREATE UNIQUE INDEX `index4` ON `tick` (`competitor_id` ASC, `problem_id` ASC);

CREATE INDEX `ix_tick_competition` ON `tick` (`competition_id` ASC);


-- -----------------------------------------------------
-- Table `user_organizer`
-- -----------------------------------------------------
CREATE TABLE IF NOT EXISTS `user_organizer` (
  `user_id` INT NOT NULL,
  `organizer_id` INT NOT NULL,
  PRIMARY KEY (`user_id`, `organizer_id`),
  CONSTRAINT `fk_user_organizer_1`
    FOREIGN KEY (`user_id`)
    REFERENCES `user` (`id`)
    ON DELETE CASCADE
    ON UPDATE RESTRICT,
  CONSTRAINT `fk_user_organizer_2`
    FOREIGN KEY (`organizer_id`)
    REFERENCES `organizer` (`id`)
    ON DELETE CASCADE
    ON UPDATE RESTRICT)
ENGINE = InnoDB
DEFAULT CHARACTER SET = utf8mb4
COLLATE = utf8mb4_unicode_ci;

CREATE INDEX `fk_user_organizer_2_idx` ON `user_organizer` (`organizer_id` ASC);


-- -----------------------------------------------------
-- Table `raffle`
-- -----------------------------------------------------
CREATE TABLE IF NOT EXISTS `raffle` (
  `id` INT NOT NULL AUTO_INCREMENT,
  `organizer_id` INT NOT NULL,
  `competition_id` VARCHAR(36) NOT NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_raffle_1`
    FOREIGN KEY (`competition_id` , `organizer_id`)
    REFERENCES `competition` (`id` , `organizer_id`)
    ON DELETE RESTRICT
    ON UPDATE RESTRICT)
ENGINE = InnoDB
DEFAULT CHARACTER SET = utf8mb4
COLLATE = utf8mb4_unicode_ci;

CREATE INDEX `fk_raffle_1_idx` ON `raffle` (`competition_id` ASC, `organizer_id` ASC);

CREATE INDEX `index3` ON `raffle` (`id` ASC, `organizer_id` ASC);


-- -----------------------------------------------------
-- Table `raffle_winner`
-- -----------------------------------------------------
CREATE TABLE IF NOT EXISTS `raffle_winner` (
  `id` INT NOT NULL AUTO_INCREMENT,
  `organizer_id` INT NOT NULL,
  `raffle_id` INT NOT NULL,
  `competitor_id` INT NOT NULL,
  `timestamp` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_raffle_winner_1`
    FOREIGN KEY (`raffle_id` , `organizer_id`)
    REFERENCES `raffle` (`id` , `organizer_id`)
    ON DELETE RESTRICT
    ON UPDATE RESTRICT,
  CONSTRAINT `fk_raffle_winner_2`
    FOREIGN KEY (`competitor_id` , `organizer_id`)
    REFERENCES `competitor` (`id` , `organizer_id`)
    ON DELETE RESTRICT
    ON UPDATE RESTRICT)
ENGINE = InnoDB
DEFAULT CHARACTER SET = utf8mb4
COLLATE = utf8mb4_unicode_ci;

CREATE INDEX `fk_raffle_winner_1_idx` ON `raffle_winner` (`raffle_id` ASC, `organizer_id` ASC);

CREATE INDEX `fk_raffle_winner_2_idx` ON `raffle_winner` (`competitor_id` ASC, `organizer_id` ASC);

CREATE UNIQUE INDEX `index4` ON `raffle_winner` (`raffle_id` ASC, `competitor_id` ASC);


-- -----------------------------------------------------
-- Table `result`
-- -----------------------------------------------------
CREATE TABLE IF NOT EXISTS `result` (
  `competitor_id` INT NOT NULL,
  `timestamp` TIMESTAMP NOT NULL,
  `score` VARCHAR(128) NOT NULL,
  `placement` INT NOT NULL,
  `finalist` TINYINT(1) NOT NULL,
  `rank_order` INT NOT NULL,
  PRIMARY KEY (`competitor_id`),
  CONSTRAINT `fk_result_1`
    FOREIGN KEY (`competitor_id`)
    REFERENCES `competitor` (`id`)
    ON DELETE CASCADE
    ON UPDATE CASCADE)
ENGINE = InnoDB
DEFAULT CHARACTER SET = utf8mb4
COLLATE = utf8mb4_unicode_ci;


-- -----------------------------------------------------
-- Table `organizer_invite`
-- -----------------------------------------------------
CREATE TABLE IF NOT EXISTS `organizer_invite` (
  `id` VARCHAR(36) NOT NULL,
  `organizer_id` INT NOT NULL,
  `expires_at` TIMESTAMP NOT NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_organizer_invite_1`
    FOREIGN KEY (`organizer_id`)
    REFERENCES `organizer` (`id`)
    ON DELETE CASCADE
    ON UPDATE CASCADE)
ENGINE = InnoDB
DEFAULT CHARACTER SET = utf8mb4
COLLATE = utf8mb4_unicode_ci;

CREATE INDEX `fk_organizer_invite_1_idx` ON `organizer_invite` (`organizer_id` ASC);


CREATE TABLE IF NOT EXISTS identity (
    id VARCHAR(36) NOT NULL,
    email VARCHAR(320) COLLATE utf8mb4_bin NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE INDEX uq_identity_email (email),
    UNIQUE INDEX uq_identity_verified (id, email)
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS legacy_identity (
    user_id INT NOT NULL,
    identity_id VARCHAR(36) NOT NULL,
    PRIMARY KEY (user_id),
    UNIQUE INDEX uq_legacy_identity (identity_id),
    CONSTRAINT fk_legacy_user FOREIGN KEY (user_id) REFERENCES user (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT fk_legacy_identity FOREIGN KEY (identity_id) REFERENCES identity (id) ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS cognito_identity (
    identity_id VARCHAR(36) NOT NULL,
    username VARCHAR(64) COLLATE utf8mb4_bin NOT NULL,
    subject VARCHAR(255) COLLATE utf8mb4_bin NULL,
    PRIMARY KEY (identity_id),
    UNIQUE INDEX uq_cognito_username (username),
    UNIQUE INDEX uq_cognito_subject (subject),
    CONSTRAINT fk_cognito_identity FOREIGN KEY (identity_id) REFERENCES identity (id) ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS identity_competitor (
    identity_id VARCHAR(36) NOT NULL,
    competition_id VARCHAR(36) NOT NULL,
    competitor_id INT NOT NULL,
    PRIMARY KEY (identity_id, competition_id),
    INDEX ix_identity_competitor_scope (competitor_id, competition_id),
    CONSTRAINT fk_competitor_identity FOREIGN KEY (identity_id) REFERENCES identity (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT fk_identity_competitor FOREIGN KEY (competitor_id, competition_id) REFERENCES competitor (id, competition_id) ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS identity_organizer (
    identity_id VARCHAR(36) NOT NULL,
    organizer_id INT NOT NULL,
    verified_email VARCHAR(320) COLLATE utf8mb4_bin NOT NULL,
    PRIMARY KEY (identity_id, organizer_id),
    INDEX ix_organizer_identity (organizer_id),
    INDEX ix_organizer_verified (identity_id, verified_email),
    CONSTRAINT fk_organizer_verified_identity FOREIGN KEY (identity_id, verified_email) REFERENCES identity (id, email) ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT fk_identity_organizer FOREIGN KEY (organizer_id) REFERENCES organizer (id) ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS identity_admin (
    identity_id VARCHAR(36) NOT NULL,
    verified_email VARCHAR(320) COLLATE utf8mb4_bin NOT NULL,
    PRIMARY KEY (identity_id),
    INDEX ix_admin_verified (identity_id, verified_email),
    CONSTRAINT fk_admin_verified_identity FOREIGN KEY (identity_id, verified_email) REFERENCES identity (id, email) ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS session (
    id VARCHAR(36) NOT NULL,
    identity_id VARCHAR(36) NOT NULL,
    secret_hash BINARY(32) NOT NULL,
    created_at TIMESTAMP NOT NULL,
    last_seen_at TIMESTAMP NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    revoked_at TIMESTAMP NULL,
    PRIMARY KEY (id),
    UNIQUE INDEX uq_session_secret (secret_hash),
    INDEX ix_session_identity (identity_id),
    INDEX ix_session_expiry (expires_at),
    CONSTRAINT fk_session_identity FOREIGN KEY (identity_id) REFERENCES identity (id) ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci;

SET SQL_MODE=@OLD_SQL_MODE;
SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS;
SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS;
