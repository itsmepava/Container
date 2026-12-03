-- Post-B/L import milestones for an awarded container (Sri Lanka Customs / BOI flow).
-- One row per milestone reached; they are recorded in order by the winning forwarder.
CREATE TABLE shipment_milestones (
  id           BIGSERIAL PRIMARY KEY,
  container_id BIGINT NOT NULL REFERENCES containers(id) ON DELETE CASCADE,
  tender_id    BIGINT NOT NULL REFERENCES tenders(id) ON DELETE CASCADE,
  kind         TEXT NOT NULL CHECK (kind IN ('cargo_received_cfs','vessel_departed','arrived_colombo','customs_boi_cleared','destuffed_ready')),
  seq          INT NOT NULL CHECK (seq BETWEEN 1 AND 5),
  occurred_at  TIMESTAMPTZ NOT NULL,
  reference    TEXT NOT NULL DEFAULT '',  -- e.g. CFS gate-in no., CUSDEC / BOI approval no.
  note         TEXT NOT NULL DEFAULT '',
  recorded_by  BIGINT REFERENCES users(id),
  recorded_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (container_id, kind),
  UNIQUE (container_id, seq)
);
CREATE INDEX shipment_milestones_tender ON shipment_milestones(tender_id);
