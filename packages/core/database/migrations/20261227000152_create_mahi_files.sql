CREATE TABLE `mahi_files` (
 id bigint unsigned AUTO_INCREMENT PRIMARY KEY,
 activity_id int unsigned NULL,
 email_id int unsigned NULL,
 name varchar(200) NOT NULL,
 content mediumblob NOT NULL,
 CHECK ((activity_id IS NULL) <> (email_id IS NULL)),
 FOREIGN KEY (activity_id) REFERENCES activities(id) ON DELETE CASCADE,
 FOREIGN KEY (email_id) REFERENCES emails(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
