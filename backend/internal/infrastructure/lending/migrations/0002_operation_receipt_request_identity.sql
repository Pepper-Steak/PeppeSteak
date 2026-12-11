ALTER TABLE lending_operation_receipts
	ADD COLUMN request_identity TEXT NOT NULL DEFAULT '';

UPDATE lending_operation_receipts
	SET request_identity = '["lending","' || kind || '","' || target_id || '"]';
