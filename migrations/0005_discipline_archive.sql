-- archived = deleted from the admin panel but kept for history (past classes, bookings, plans sold).
ALTER TABLE disciplines ADD COLUMN archived BOOLEAN NOT NULL DEFAULT FALSE;
