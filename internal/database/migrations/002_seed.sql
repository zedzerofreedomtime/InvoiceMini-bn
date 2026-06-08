INSERT INTO users (id, full_name, email, password_hash)
VALUES
	(1, 'InvoiceMini Admin', 'admin@invoicemini.local', '$2a$10$XM31MT5PaStekDQMBxEgcO6UT2eIf4chUEc5dWNfN/6ZyWmYV5JbW')
ON CONFLICT (email) DO NOTHING;

INSERT INTO business_settings (
	id,
	business_name,
	logo_url,
	address,
	phone,
	tax_id,
	quotation_prefix,
	invoice_prefix,
	receipt_prefix
)
VALUES (
	1,
	'InvoiceMini Studio',
	'',
	'99 Sathorn Road, Bangkok 10120',
	'02-555-0101',
	'0105566999999',
	'QT',
	'INV',
	'RC'
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO customers (id, name, company_name, email, phone, address, tax_id, contact_person)
VALUES
	(1, 'Anan Chai', 'Siam Digital Co., Ltd.', 'anan@siamdigital.co.th', '089-123-4567', '88 Rama 9 Road, Bangkok', '0105566000001', 'Anan'),
	(2, 'Mali Wong', 'North Star Retail', 'mali@northstar.co.th', '081-222-8899', '12 Nimmanhaemin Road, Chiang Mai', '0505566000002', 'Mali')
ON CONFLICT (id) DO NOTHING;

INSERT INTO products (id, name, description, unit_price, unit, category)
VALUES
	(1, 'Website Landing Page', 'Design and build a campaign landing page', 18000, 'job', 'Web'),
	(2, 'Monthly Maintenance', 'Monthly support and small content updates', 6500, 'month', 'Service'),
	(3, 'PDF Template Setup', 'Document template setup with logo and business details', 4200, 'set', 'Document')
ON CONFLICT (id) DO NOTHING;

INSERT INTO documents (
	id,
	document_type,
	document_no,
	customer_id,
	invoice_no,
	issue_date,
	expiry_date,
	due_date,
	paid_at,
	status,
	vat_enabled,
	notes,
	subtotal,
	discount_amount,
	vat_amount,
	grand_total,
	source_document_id,
	created_at
)
VALUES
	(1, 'quotation', 'QT-2026-0001', 1, '', '2026-06-01', '2026-06-15', NULL, NULL, 'Sent', TRUE, 'Pay 50% before kickoff', 24500, 1000, 1645, 25145, NULL, '2026-06-01T08:30:00Z'),
	(2, 'quotation', 'QT-2026-0002', 2, '', '2026-06-04', '2026-06-18', NULL, NULL, 'Draft', FALSE, '', 8400, 0, 0, 8400, NULL, '2026-06-04T10:00:00Z'),
	(3, 'invoice', 'INV-2026-0001', 1, '', '2026-06-02', NULL, '2026-06-16', NULL, 'Unpaid', TRUE, '', 24500, 1000, 1645, 25145, 1, '2026-06-02T09:00:00Z'),
	(4, 'invoice', 'INV-2026-0002', 2, '', '2026-05-12', NULL, '2026-05-26', NULL, 'Overdue', FALSE, '', 13000, 0, 0, 13000, NULL, '2026-05-12T09:00:00Z'),
	(5, 'receipt', 'RC-2026-0001', 1, 'INV-2026-0000', '2026-05-25', NULL, NULL, NULL, 'Issued', TRUE, '', 18000, 0, 1260, 19260, NULL, '2026-05-25T08:00:00Z')
ON CONFLICT (id) DO NOTHING;

INSERT INTO document_items (id, document_id, product_id, description, quantity, unit_price, discount, total, sort_order)
VALUES
	(1, 1, 1, 'Website Landing Page', 1, 18000, 0, 18000, 1),
	(2, 1, 2, 'Monthly Maintenance', 1, 6500, 1000, 5500, 2),
	(3, 2, 3, 'PDF Template Setup', 2, 4200, 0, 8400, 1),
	(4, 3, 1, 'Website Landing Page', 1, 18000, 0, 18000, 1),
	(5, 3, 2, 'Monthly Maintenance', 1, 6500, 1000, 5500, 2),
	(6, 4, 2, 'Monthly Maintenance', 2, 6500, 0, 13000, 1),
	(7, 5, 1, 'Website Landing Page', 1, 18000, 0, 18000, 1)
ON CONFLICT (id) DO NOTHING;

SELECT setval('users_id_seq', GREATEST((SELECT COALESCE(MAX(id), 1) FROM users), 1), TRUE);
SELECT setval('customers_id_seq', GREATEST((SELECT COALESCE(MAX(id), 1) FROM customers), 1), TRUE);
SELECT setval('products_id_seq', GREATEST((SELECT COALESCE(MAX(id), 1) FROM products), 1), TRUE);
SELECT setval('documents_id_seq', GREATEST((SELECT COALESCE(MAX(id), 1) FROM documents), 1), TRUE);
SELECT setval('document_items_id_seq', GREATEST((SELECT COALESCE(MAX(id), 1) FROM document_items), 1), TRUE);
