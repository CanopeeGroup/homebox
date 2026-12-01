-- +goose Up
ALTER TABLE entity_templates ADD COLUMN family varchar(255) NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE entity_templates DROP COLUMN family;
