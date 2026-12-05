-- akun demo (password: password123). ON CONFLICT biar aman dijalankan ulang
INSERT INTO members (id, name, email, phone, password_hash) VALUES
    (1, 'Budi Santoso', 'budi@example.com', '081234567890',
     '$2a$10$CFgQmgPrsOFYa/MDOc/RCud49j58LlD1LeYP7K1o6l8DrTfRpOA5O')
ON CONFLICT (id) DO UPDATE SET
    name          = excluded.name,
    email         = excluded.email,
    phone         = excluded.phone,
    password_hash = excluded.password_hash;
