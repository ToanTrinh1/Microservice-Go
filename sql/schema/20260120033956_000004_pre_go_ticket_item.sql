-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS pre_go_ticket_item (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    description TEXT,
    stock_initial INT NOT NULL DEFAULT 0,
    stock_available INT NOT NULL DEFAULT 0,
    is_stock_prepared BOOLEAN NOT NULL DEFAULT FALSE,
    price_original BIGINT NOT NULL DEFAULT 0,
    price_flash BIGINT NOT NULL DEFAULT 0,
    sale_start_time TIMESTAMP NOT NULL,
    sale_end_time TIMESTAMP,
    status INT NOT NULL DEFAULT 0,
    activity_id BIGINT NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

COMMENT ON TABLE pre_go_ticket_item IS 'Table for ticket details';
COMMENT ON COLUMN pre_go_ticket_item.id IS 'Primary key';
COMMENT ON COLUMN pre_go_ticket_item.name IS 'Ticket title';
COMMENT ON COLUMN pre_go_ticket_item.description IS 'Ticket description';
COMMENT ON COLUMN pre_go_ticket_item.stock_initial IS 'Initial stock quantity (e.g., 1000 tickets)';
COMMENT ON COLUMN pre_go_ticket_item.stock_available IS 'Current available stock (e.g., 900 tickets)';
COMMENT ON COLUMN pre_go_ticket_item.is_stock_prepared IS 'Indicates if stock is pre-warmed (warm up cache)';
COMMENT ON COLUMN pre_go_ticket_item.price_original IS 'Original ticket price';
COMMENT ON COLUMN pre_go_ticket_item.price_flash IS 'Discounted price during flash sale';
COMMENT ON COLUMN pre_go_ticket_item.sale_start_time IS 'Flash sale start time';
COMMENT ON COLUMN pre_go_ticket_item.sale_end_time IS 'Flash sale end time';
COMMENT ON COLUMN pre_go_ticket_item.status IS 'Ticket status (e.g., active/inactive)';
COMMENT ON COLUMN pre_go_ticket_item.activity_id IS 'ID of associated activity';
COMMENT ON COLUMN pre_go_ticket_item.updated_at IS 'Timestamp of the last update';
COMMENT ON COLUMN pre_go_ticket_item.created_at IS 'Creation timestamp';

CREATE INDEX idx_pre_go_ticket_item_end_time ON pre_go_ticket_item(sale_end_time);
CREATE INDEX idx_pre_go_ticket_item_start_time ON pre_go_ticket_item(sale_start_time);
CREATE INDEX idx_pre_go_ticket_item_status ON pre_go_ticket_item(status);
CREATE INDEX idx_pre_go_ticket_item_activity_id ON pre_go_ticket_item(activity_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS pre_go_ticket_item;
-- +goose StatementEnd
