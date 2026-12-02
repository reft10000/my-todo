-- Modify "todos" table
ALTER TABLE `todos` ADD COLUMN `description` longtext NOT NULL AFTER `title`;
