ALTER TABLE entity_state_events DROP CONSTRAINT IF EXISTS entity_state_events_entity_type_check;
ALTER TABLE entity_state_events ADD CONSTRAINT entity_state_events_entity_type_check
    CHECK (entity_type IN ('unit_of_work', 'subject', 'client'));
