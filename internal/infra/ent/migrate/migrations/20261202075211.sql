-- Modify "todos" table
ALTER TABLE `todos` ADD INDEX `todo_status_created_at` (`status`, `created_at`);
