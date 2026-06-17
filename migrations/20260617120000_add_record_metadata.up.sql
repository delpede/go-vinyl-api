ALTER TABLE records
  ADD COLUMN label TEXT,
  ADD COLUMN format TEXT,
  ADD COLUMN release_year INTEGER,
  ADD COLUMN country TEXT,
  ADD COLUMN condition TEXT,
  ADD COLUMN notes TEXT;
