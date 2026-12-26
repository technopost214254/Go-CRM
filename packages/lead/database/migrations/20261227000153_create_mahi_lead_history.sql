CREATE TABLE `mahi_lead_history` (
 id bigint unsigned AUTO_INCREMENT PRIMARY KEY,
 lead_id int unsigned NOT NULL,
 actor_id int unsigned NULL,
 title varchar(650) NOT NULL,
 created_at datetime NOT NULL,
 FOREIGN KEY (lead_id) REFERENCES leads(id) ON DELETE CASCADE,
 FOREIGN KEY (actor_id) REFERENCES users(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
