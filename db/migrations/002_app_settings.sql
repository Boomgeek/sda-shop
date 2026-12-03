-- 002_app_settings.sql : ค่าตั้งค่าของร้าน เก็บเป็นคู่ key / value
-- GET /healthz อ่าน app_version จากตารางนี้ ถ้าอ่านได้แปลว่าฐานข้อมูลยังต่อได้

CREATE TABLE IF NOT EXISTS app_settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

INSERT INTO app_settings (key, value) VALUES ('app_version', '1.0.0')
ON CONFLICT (key) DO NOTHING;
