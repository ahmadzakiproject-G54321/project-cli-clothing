-- Ubah user yang sudah ada menjadi admin
-- untuk mendefinisikan akun mana saja yang mau dijadikan admin, ubah email dari `user_email`
UPDATE `users` SET `user_role` = 'admin' WHERE `user_email` = 'zaki@email.com';
UPDATE `users` SET `user_role` = 'admin' WHERE `user_email` = 'nicholas@email.com';

-- Ubah user yang sudah ada menjadi customer
-- untuk mendefinisikan akun mana saja yang mau dijadikan customer, ubah email dari `user_email`
UPDATE `users` SET `user_role` = 'customer' WHERE `user_email` = 'customer1@email.com';
UPDATE `users` SET `user_role` = 'customer' WHERE `user_email` = 'customer2@email.com';
UPDATE `users` SET `user_role` = 'customer' WHERE `user_email` = 'customer3@email.com';
