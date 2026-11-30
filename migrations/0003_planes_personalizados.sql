-- Nueva oferta (nov 2026): entrenamiento personalizado 1 a 1 y semi personalizado (máx. 3).
-- Reemplaza la oferta anterior: planes y disciplinas viejos quedan inactivos (no se borran: tienen ventas y reservas).

-- A plan can be limited to one modality, and can forbid getting a cancelled class back.
ALTER TABLE plans ADD COLUMN discipline_id BIGINT REFERENCES disciplines (id) ON DELETE SET NULL; -- NULL = any class
ALTER TABLE plans ADD COLUMN recover_credit BOOLEAN NOT NULL DEFAULT TRUE;
-- Memberships keep a snapshot, like plan_name, so editing a plan doesn't change what was already sold.
ALTER TABLE memberships ADD COLUMN discipline_id BIGINT REFERENCES disciplines (id) ON DELETE SET NULL;
ALTER TABLE memberships ADD COLUMN recover_credit BOOLEAN NOT NULL DEFAULT TRUE;

UPDATE plans SET active = FALSE, featured = FALSE;
UPDATE disciplines SET active = FALSE;

INSERT INTO disciplines (slug, name, tagline, short, description, duration_min, price, image, uses_credit, sort) VALUES
('personalizado', 'Personalizado 1 a 1', 'Tu coach, solo para ti', 'Entrenamiento 1 a 1 para tu objetivo.',
 'Entrenamiento personalizado para un objetivo específico. Incluye evaluación de capacidades físicas, evaluación antropométrica y 15 min de recuperación.',
 60, 35000, 'fuerza', TRUE, 1),
('semi-personalizado', 'Semi personalizado', 'Máximo 3 personas', 'Grupos de 1 a 3 personas.',
 'Entrenamiento guiado en grupos de máximo 3 personas, con la atención de un coach y el ritmo de un equipo.',
 60, 30000, 'funcional', TRUE, 2);

INSERT INTO plans (slug, name, price, period_days, credits, booking_window_days, perks, featured, sellable, sort, discipline_id, recover_credit)
SELECT v.slug, v.name, v.price, 30, v.credits, 14, v.perks, v.featured, TRUE, v.sort, d.id, v.recover
FROM (VALUES
  ('personalizado-1', 'Personalizado · 1 por semana', 140000, 4, 'personalizado', 1, FALSE, TRUE,
   ARRAY['1 sesión por semana (4 al mes)', '$35.000 por sesión', 'Evaluación física y antropométrica', '15 min de recuperación']),
  ('personalizado-2', 'Personalizado · 2 por semana', 250000, 8, 'personalizado', 2, FALSE, TRUE,
   ARRAY['2 sesiones por semana (8 al mes)', '$62.500 por semana', 'Evaluación física y antropométrica', '15 min de recuperación']),
  ('personalizado-3', 'Personalizado · 3 por semana', 360000, 12, 'personalizado', 3, FALSE, TRUE,
   ARRAY['3 sesiones por semana (12 al mes)', '$90.000 por semana', 'Evaluación física y antropométrica', '15 min de recuperación']),
  ('personalizado-4', 'Personalizado · 4 por semana', 460000, 16, 'personalizado', 4, FALSE, TRUE,
   ARRAY['4 sesiones por semana (16 al mes)', '$115.000 por semana', 'Evaluación física y antropométrica', '15 min de recuperación']),
  ('semi-1', 'Semi personalizado · 1 por semana', 120000, 4, 'semi-personalizado', 11, FALSE, TRUE,
   ARRAY['1 sesión por semana (4 al mes)', '$30.000 por semana', 'Grupos de máximo 3 personas']),
  ('semi-2', 'Semi personalizado · 2 por semana', 200000, 8, 'semi-personalizado', 12, FALSE, TRUE,
   ARRAY['2 sesiones por semana (8 al mes)', '$50.000 por semana', 'Grupos de máximo 3 personas']),
  ('semi-3', 'Semi personalizado · 3 por semana', 240000, 12, 'semi-personalizado', 13, FALSE, TRUE,
   ARRAY['3 sesiones por semana (12 al mes)', '$60.000 por semana', 'Grupos de máximo 3 personas']),
  ('semi-4', 'Semi personalizado · 4 por semana', 288000, 16, 'semi-personalizado', 14, FALSE, TRUE,
   ARRAY['4 sesiones por semana (16 al mes)', '$72.000 por semana', 'Grupos de máximo 3 personas']),
  ('promo-20', 'Promo 20 sesiones', 240000, 20, 'semi-personalizado', 20, TRUE, FALSE,
   ARRAY['20 sesiones semi personalizadas al mes', 'Cada clase a $12.000', 'Las clases perdidas no se recuperan'])
) AS v(slug, name, price, credits, disc, sort, featured, recover, perks)
JOIN disciplines d ON d.slug = v.disc;
