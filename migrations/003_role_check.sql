-- Modul 6: constraint CHECK pada kolom role.
--
-- Layer service menolak nilai tak dikenal lewat validRoles;
-- constraint CHECK adalah jaring pengaman terakhir di database
-- agar skema tak berubah saat ada bug di kode yang menulis
-- role 'superuser' ke kolom.
ALTER TABLE users
  ADD CONSTRAINT users_role_check CHECK (role IN ('user', 'admin'));
