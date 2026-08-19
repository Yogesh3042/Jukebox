ALTER TABLE songs
ADD COLUMN IF NOT EXISTS paused_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_songs_party_current
ON songs (party_id, status, started_at DESC);
