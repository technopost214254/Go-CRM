CREATE TABLE `sessions` (
  `token` char(43) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `data` blob NOT NULL,
  `expiry` datetime(6) NOT NULL,
  PRIMARY KEY (`token`),
  KEY `sessions_expiry_idx` (`expiry`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
