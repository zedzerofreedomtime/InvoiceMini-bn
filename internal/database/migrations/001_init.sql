CREATE TABLE users (
	id BIGSERIAL PRIMARY KEY,
	full_name TEXT NOT NULL,
	email TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE business_settings (
	id INTEGER PRIMARY KEY DEFAULT 1,
	business_name TEXT NOT NULL,
	logo_url TEXT NOT NULL DEFAULT '',
	address TEXT NOT NULL,
	phone TEXT NOT NULL,
	tax_id TEXT NOT NULL,
	quotation_prefix TEXT NOT NULL DEFAULT 'QT',
	invoice_prefix TEXT NOT NULL DEFAULT 'INV',
	receipt_prefix TEXT NOT NULL DEFAULT 'RC',
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	CONSTRAINT business_settings_singleton CHECK (id = 1)
);

CREATE TABLE customers (
	id BIGSERIAL PRIMARY KEY,
	name TEXT NOT NULL,
	company_name TEXT NOT NULL DEFAULT '',
	email TEXT NOT NULL DEFAULT '',
	phone TEXT NOT NULL DEFAULT '',
	address TEXT NOT NULL DEFAULT '',
	tax_id TEXT NOT NULL DEFAULT '',
	contact_person TEXT NOT NULL DEFAULT '',
	created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE products (
	id BIGSERIAL PRIMARY KEY,
	name TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	unit_price NUMERIC(14,2) NOT NULL DEFAULT 0,
	unit TEXT NOT NULL,
	category TEXT NOT NULL DEFAULT '',
	created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE documents (
	id BIGSERIAL PRIMARY KEY,
	document_type TEXT NOT NULL CHECK (document_type IN ('quotation', 'invoice', 'receipt')),
	document_no TEXT NOT NULL UNIQUE,
	customer_id BIGINT NOT NULL REFERENCES customers(id),
	invoice_no TEXT NOT NULL DEFAULT '',
	issue_date DATE NOT NULL,
	expiry_date DATE,
	due_date DATE,
	paid_at TIMESTAMPTZ,
	status TEXT NOT NULL,
	vat_enabled BOOLEAN NOT NULL DEFAULT TRUE,
	notes TEXT NOT NULL DEFAULT '',
	subtotal NUMERIC(14,2) NOT NULL DEFAULT 0,
	discount_amount NUMERIC(14,2) NOT NULL DEFAULT 0,
	vat_amount NUMERIC(14,2) NOT NULL DEFAULT 0,
	grand_total NUMERIC(14,2) NOT NULL DEFAULT 0,
	source_document_id BIGINT REFERENCES documents(id) ON DELETE SET NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX documents_type_created_idx ON documents(document_type, created_at DESC);
CREATE INDEX documents_customer_idx ON documents(customer_id);
CREATE INDEX documents_source_idx ON documents(source_document_id);

CREATE TABLE document_items (
	id BIGSERIAL PRIMARY KEY,
	document_id BIGINT NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
	product_id BIGINT REFERENCES products(id) ON DELETE SET NULL,
	description TEXT NOT NULL,
	quantity NUMERIC(14,2) NOT NULL DEFAULT 0,
	unit_price NUMERIC(14,2) NOT NULL DEFAULT 0,
	discount NUMERIC(14,2) NOT NULL DEFAULT 0,
	total NUMERIC(14,2) NOT NULL DEFAULT 0,
	sort_order INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX document_items_document_idx ON document_items(document_id, sort_order, id);

