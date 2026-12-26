-- +goose Up
-- A cart or request line can override the automatic material choice with a JSON
-- object mapping inventory unit ids to the quantity consumed from each stack.
-- An empty value keeps the automatic planner selection.
ALTER TABLE craft_cart_lines ADD COLUMN selection TEXT NOT NULL DEFAULT '';
ALTER TABLE craft_request_lines ADD COLUMN selection TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE craft_cart_lines DROP COLUMN selection;
ALTER TABLE craft_request_lines DROP COLUMN selection;
