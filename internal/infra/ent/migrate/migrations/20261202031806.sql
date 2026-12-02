-- Modify "todos" table
ALTER TABLE `todos` ADD COLUMN `due_date` date NULL AFTER `status`;
