package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zedzerofreedomtime/InvoiceMini-bn/internal/models"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrInvalidInput = errors.New("invalid input")
	ErrConflict     = errors.New("conflict")
)

type Store struct {
	db *pgxpool.Pool
}

type scanner interface {
	Scan(dest ...any) error
}

type runner interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func New(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

func (s *Store) Ping(ctx context.Context) error {
	return s.db.Ping(ctx)
}

func IsNotFound(err error) bool {
	return errors.Is(err, ErrNotFound)
}

func IsInvalidInput(err error) bool {
	return errors.Is(err, ErrInvalidInput)
}

func IsConflict(err error) bool {
	return errors.Is(err, ErrConflict)
}

func invalidf(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidInput, fmt.Sprintf(format, args...))
}

func conflictf(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrConflict, fmt.Sprintf(format, args...))
}

func (s *Store) FindUserByEmail(ctx context.Context, email string) (models.User, bool, error) {
	var user models.User
	err := s.db.QueryRow(ctx, `
		SELECT id, full_name, email, password_hash
		FROM users
		WHERE lower(email) = lower($1)
	`, email).Scan(&user.ID, &user.FullName, &user.Email, &user.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, false, nil
	}
	if err != nil {
		return models.User{}, false, err
	}
	return user, true, nil
}

func (s *Store) CreateUser(ctx context.Context, fullName, email, passwordHash string) (models.User, error) {
	var user models.User
	err := s.db.QueryRow(ctx, `
		INSERT INTO users (full_name, email, password_hash)
		VALUES ($1, lower($2), $3)
		RETURNING id, full_name, email, password_hash
	`, fullName, email, passwordHash).Scan(&user.ID, &user.FullName, &user.Email, &user.PasswordHash)
	return user, err
}

func (s *Store) ListCustomers(ctx context.Context) ([]models.Customer, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, name, company_name, email, phone, address, tax_id, contact_person
		FROM customers
		ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	customers := make([]models.Customer, 0)
	for rows.Next() {
		customer, err := scanCustomer(rows)
		if err != nil {
			return nil, err
		}
		customers = append(customers, customer)
	}
	return customers, rows.Err()
}

func (s *Store) GetCustomer(ctx context.Context, id int64) (models.Customer, error) {
	customer, err := scanCustomer(s.db.QueryRow(ctx, `
		SELECT id, name, company_name, email, phone, address, tax_id, contact_person
		FROM customers
		WHERE id = $1
	`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Customer{}, ErrNotFound
	}
	return customer, err
}

func (s *Store) CreateCustomer(ctx context.Context, customer models.Customer) (models.Customer, error) {
	if strings.TrimSpace(customer.Name) == "" {
		return models.Customer{}, invalidf("customer name is required")
	}

	var id int64
	err := s.db.QueryRow(ctx, `
		INSERT INTO customers (name, company_name, email, phone, address, tax_id, contact_person)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`, clean(customer.Name), clean(customer.CompanyName), clean(customer.Email), clean(customer.Phone), clean(customer.Address), clean(customer.TaxID), clean(customer.ContactPerson)).Scan(&id)
	if err != nil {
		return models.Customer{}, err
	}
	return s.GetCustomer(ctx, id)
}

func (s *Store) UpdateCustomer(ctx context.Context, id int64, customer models.Customer) (models.Customer, error) {
	if strings.TrimSpace(customer.Name) == "" {
		return models.Customer{}, invalidf("customer name is required")
	}

	tag, err := s.db.Exec(ctx, `
		UPDATE customers
		SET name = $1,
			company_name = $2,
			email = $3,
			phone = $4,
			address = $5,
			tax_id = $6,
			contact_person = $7,
			updated_at = now()
		WHERE id = $8
	`, clean(customer.Name), clean(customer.CompanyName), clean(customer.Email), clean(customer.Phone), clean(customer.Address), clean(customer.TaxID), clean(customer.ContactPerson), id)
	if err != nil {
		return models.Customer{}, err
	}
	if tag.RowsAffected() == 0 {
		return models.Customer{}, ErrNotFound
	}
	return s.GetCustomer(ctx, id)
}

func (s *Store) DeleteCustomer(ctx context.Context, id int64) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM customers WHERE id = $1`, id)
	if err != nil {
		if strings.Contains(err.Error(), "documents_customer_id_fkey") {
			return conflictf("customer has documents")
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func scanCustomer(row scanner) (models.Customer, error) {
	var customer models.Customer
	err := row.Scan(
		&customer.ID,
		&customer.Name,
		&customer.CompanyName,
		&customer.Email,
		&customer.Phone,
		&customer.Address,
		&customer.TaxID,
		&customer.ContactPerson,
	)
	return customer, err
}

func (s *Store) ListProducts(ctx context.Context) ([]models.Product, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, name, description, unit_price, unit, category
		FROM products
		ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := make([]models.Product, 0)
	for rows.Next() {
		product, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}
	return products, rows.Err()
}

func (s *Store) GetProduct(ctx context.Context, id int64) (models.Product, error) {
	product, err := scanProduct(s.db.QueryRow(ctx, `
		SELECT id, name, description, unit_price, unit, category
		FROM products
		WHERE id = $1
	`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Product{}, ErrNotFound
	}
	return product, err
}

func (s *Store) CreateProduct(ctx context.Context, product models.Product) (models.Product, error) {
	if strings.TrimSpace(product.Name) == "" {
		return models.Product{}, invalidf("product name is required")
	}
	if strings.TrimSpace(product.Unit) == "" {
		return models.Product{}, invalidf("product unit is required")
	}

	var id int64
	err := s.db.QueryRow(ctx, `
		INSERT INTO products (name, description, unit_price, unit, category)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`, clean(product.Name), clean(product.Description), roundMoney(product.UnitPrice), clean(product.Unit), clean(product.Category)).Scan(&id)
	if err != nil {
		return models.Product{}, err
	}
	return s.GetProduct(ctx, id)
}

func (s *Store) UpdateProduct(ctx context.Context, id int64, product models.Product) (models.Product, error) {
	if strings.TrimSpace(product.Name) == "" {
		return models.Product{}, invalidf("product name is required")
	}
	if strings.TrimSpace(product.Unit) == "" {
		return models.Product{}, invalidf("product unit is required")
	}

	tag, err := s.db.Exec(ctx, `
		UPDATE products
		SET name = $1,
			description = $2,
			unit_price = $3,
			unit = $4,
			category = $5,
			updated_at = now()
		WHERE id = $6
	`, clean(product.Name), clean(product.Description), roundMoney(product.UnitPrice), clean(product.Unit), clean(product.Category), id)
	if err != nil {
		return models.Product{}, err
	}
	if tag.RowsAffected() == 0 {
		return models.Product{}, ErrNotFound
	}
	return s.GetProduct(ctx, id)
}

func (s *Store) DeleteProduct(ctx context.Context, id int64) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func scanProduct(row scanner) (models.Product, error) {
	var product models.Product
	err := row.Scan(
		&product.ID,
		&product.Name,
		&product.Description,
		&product.UnitPrice,
		&product.Unit,
		&product.Category,
	)
	return product, err
}

func (s *Store) GetBusinessSettings(ctx context.Context) (models.BusinessSettings, error) {
	settings, err := scanBusinessSettings(s.db.QueryRow(ctx, `
		SELECT business_name, logo_url, address, phone, tax_id, quotation_prefix, invoice_prefix, receipt_prefix
		FROM business_settings
		WHERE id = 1
	`))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.BusinessSettings{}, ErrNotFound
	}
	return settings, err
}

func (s *Store) UpdateBusinessSettings(ctx context.Context, settings models.BusinessSettings) (models.BusinessSettings, error) {
	if strings.TrimSpace(settings.BusinessName) == "" {
		return models.BusinessSettings{}, invalidf("business name is required")
	}
	if strings.TrimSpace(settings.Address) == "" {
		return models.BusinessSettings{}, invalidf("address is required")
	}

	_, err := s.db.Exec(ctx, `
		INSERT INTO business_settings (
			id,
			business_name,
			logo_url,
			address,
			phone,
			tax_id,
			quotation_prefix,
			invoice_prefix,
			receipt_prefix,
			updated_at
		)
		VALUES (1, $1, $2, $3, $4, $5, $6, $7, $8, now())
		ON CONFLICT (id) DO UPDATE
		SET business_name = EXCLUDED.business_name,
			logo_url = EXCLUDED.logo_url,
			address = EXCLUDED.address,
			phone = EXCLUDED.phone,
			tax_id = EXCLUDED.tax_id,
			quotation_prefix = EXCLUDED.quotation_prefix,
			invoice_prefix = EXCLUDED.invoice_prefix,
			receipt_prefix = EXCLUDED.receipt_prefix,
			updated_at = now()
	`, clean(settings.BusinessName), clean(settings.LogoURL), clean(settings.Address), clean(settings.Phone), clean(settings.TaxID), prefixOrDefault(settings.QuotationPrefix, "QT"), prefixOrDefault(settings.InvoicePrefix, "INV"), prefixOrDefault(settings.ReceiptPrefix, "RC"))
	if err != nil {
		return models.BusinessSettings{}, err
	}
	return s.GetBusinessSettings(ctx)
}

func scanBusinessSettings(row scanner) (models.BusinessSettings, error) {
	var settings models.BusinessSettings
	err := row.Scan(
		&settings.BusinessName,
		&settings.LogoURL,
		&settings.Address,
		&settings.Phone,
		&settings.TaxID,
		&settings.QuotationPrefix,
		&settings.InvoicePrefix,
		&settings.ReceiptPrefix,
	)
	return settings, err
}

func (s *Store) ListQuotations(ctx context.Context) ([]models.Quotation, error) {
	rows, err := s.db.Query(ctx, quotationSelect()+` ORDER BY d.created_at DESC, d.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	quotations := make([]models.Quotation, 0)
	for rows.Next() {
		quotation, err := s.scanQuotation(ctx, rows)
		if err != nil {
			return nil, err
		}
		quotations = append(quotations, quotation)
	}
	return quotations, rows.Err()
}

func (s *Store) GetQuotation(ctx context.Context, id int64) (models.Quotation, error) {
	quotation, err := s.scanQuotation(ctx, s.db.QueryRow(ctx, quotationSelect()+` AND d.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Quotation{}, ErrNotFound
	}
	return quotation, err
}

func (s *Store) CreateQuotation(ctx context.Context, payload models.CreateQuotationPayload) (models.Quotation, error) {
	issueDate, err := parseDate("issueDate", payload.IssueDate)
	if err != nil {
		return models.Quotation{}, err
	}
	expiryDate, err := parseDate("expiryDate", payload.ExpiryDate)
	if err != nil {
		return models.Quotation{}, err
	}
	if payload.CustomerID <= 0 {
		return models.Quotation{}, invalidf("customerId is required")
	}
	if err := validateCreateItems(payload.Items); err != nil {
		return models.Quotation{}, err
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return models.Quotation{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var customerExists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM customers WHERE id = $1)`, payload.CustomerID).Scan(&customerExists); err != nil {
		return models.Quotation{}, err
	}
	if !customerExists {
		return models.Quotation{}, invalidf("customer does not exist")
	}

	documentNo, err := nextDocumentNo(ctx, tx, "quotation", issueDate)
	if err != nil {
		return models.Quotation{}, err
	}
	totals := calculateTotals(payload.DiscountAmount, payload.VATEnabled, payload.Items)

	var id int64
	err = tx.QueryRow(ctx, `
		INSERT INTO documents (
			document_type,
			document_no,
			customer_id,
			issue_date,
			expiry_date,
			status,
			vat_enabled,
			notes,
			subtotal,
			discount_amount,
			vat_amount,
			grand_total
		)
		VALUES ('quotation', $1, $2, $3, $4, 'Draft', $5, $6, $7, $8, $9, $10)
		RETURNING id
	`, documentNo, payload.CustomerID, issueDate, expiryDate, payload.VATEnabled, clean(payload.Notes), totals.Subtotal, totals.DiscountAmount, totals.VATAmount, totals.GrandTotal).Scan(&id)
	if err != nil {
		return models.Quotation{}, err
	}
	if err := insertDocumentItems(ctx, tx, id, payload.Items); err != nil {
		return models.Quotation{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return models.Quotation{}, err
	}
	return s.GetQuotation(ctx, id)
}

func (s *Store) UpdateQuotationStatus(ctx context.Context, id int64, status string) error {
	if !allowedStatus(status, "Draft", "Sent", "Accepted", "Cancelled") {
		return invalidf("unsupported quotation status")
	}
	tag, err := s.db.Exec(ctx, `
		UPDATE documents
		SET status = $1, updated_at = now()
		WHERE id = $2 AND document_type = 'quotation'
	`, status, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ConvertQuotationToInvoice(ctx context.Context, id int64) (int64, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var existingID int64
	err = tx.QueryRow(ctx, `
		SELECT id
		FROM documents
		WHERE document_type = 'invoice' AND source_document_id = $1
		ORDER BY id
		LIMIT 1
	`, id).Scan(&existingID)
	if err == nil {
		return existingID, nil
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}

	var quotation struct {
		CustomerID     int64
		VATEnabled     bool
		Notes          string
		Subtotal       float64
		DiscountAmount float64
		VATAmount      float64
		GrandTotal     float64
	}
	err = tx.QueryRow(ctx, `
		SELECT customer_id, vat_enabled, notes, subtotal, discount_amount, vat_amount, grand_total
		FROM documents
		WHERE id = $1 AND document_type = 'quotation'
	`, id).Scan(&quotation.CustomerID, &quotation.VATEnabled, &quotation.Notes, &quotation.Subtotal, &quotation.DiscountAmount, &quotation.VATAmount, &quotation.GrandTotal)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, err
	}

	issueDate := time.Now()
	dueDate := issueDate.AddDate(0, 0, 14)
	documentNo, err := nextDocumentNo(ctx, tx, "invoice", issueDate)
	if err != nil {
		return 0, err
	}

	var invoiceID int64
	err = tx.QueryRow(ctx, `
		INSERT INTO documents (
			document_type,
			document_no,
			customer_id,
			issue_date,
			due_date,
			status,
			vat_enabled,
			notes,
			subtotal,
			discount_amount,
			vat_amount,
			grand_total,
			source_document_id
		)
		VALUES ('invoice', $1, $2, $3, $4, 'Unpaid', $5, $6, $7, $8, $9, $10, $11)
		RETURNING id
	`, documentNo, quotation.CustomerID, issueDate, dueDate, quotation.VATEnabled, quotation.Notes, quotation.Subtotal, quotation.DiscountAmount, quotation.VATAmount, quotation.GrandTotal, id).Scan(&invoiceID)
	if err != nil {
		return 0, err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO document_items (document_id, product_id, description, quantity, unit_price, discount, total, sort_order)
		SELECT $1, product_id, description, quantity, unit_price, discount, total, sort_order
		FROM document_items
		WHERE document_id = $2
		ORDER BY sort_order, id
	`, invoiceID, id); err != nil {
		return 0, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE documents
		SET status = 'Accepted', updated_at = now()
		WHERE id = $1 AND document_type = 'quotation' AND status <> 'Cancelled'
	`, id); err != nil {
		return 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return invoiceID, nil
}

func (s *Store) ListInvoices(ctx context.Context) ([]models.Invoice, error) {
	rows, err := s.db.Query(ctx, invoiceSelect()+` ORDER BY d.created_at DESC, d.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	invoices := make([]models.Invoice, 0)
	for rows.Next() {
		invoice, err := s.scanInvoice(ctx, rows)
		if err != nil {
			return nil, err
		}
		invoices = append(invoices, invoice)
	}
	return invoices, rows.Err()
}

func (s *Store) GetInvoice(ctx context.Context, id int64) (models.Invoice, error) {
	invoice, err := s.scanInvoice(ctx, s.db.QueryRow(ctx, invoiceSelect()+` AND d.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Invoice{}, ErrNotFound
	}
	return invoice, err
}

func (s *Store) UpdateInvoiceStatus(ctx context.Context, id int64, status string) error {
	if !allowedStatus(status, "Unpaid", "Paid", "Overdue", "Cancelled") {
		return invalidf("unsupported invoice status")
	}

	var tag pgconn.CommandTag
	var err error
	if status == "Paid" {
		tag, err = s.db.Exec(ctx, `
			UPDATE documents
			SET status = $1, paid_at = COALESCE(paid_at, now()), updated_at = now()
			WHERE id = $2 AND document_type = 'invoice'
		`, status, id)
	} else {
		tag, err = s.db.Exec(ctx, `
			UPDATE documents
			SET status = $1, paid_at = NULL, updated_at = now()
			WHERE id = $2 AND document_type = 'invoice'
		`, status, id)
	}
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) PayInvoice(ctx context.Context, id int64) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var invoice struct {
		DocumentNo     string
		CustomerID     int64
		VATEnabled     bool
		Notes          string
		Subtotal       float64
		DiscountAmount float64
		VATAmount      float64
		GrandTotal     float64
	}
	err = tx.QueryRow(ctx, `
		SELECT document_no, customer_id, vat_enabled, notes, subtotal, discount_amount, vat_amount, grand_total
		FROM documents
		WHERE id = $1 AND document_type = 'invoice'
	`, id).Scan(&invoice.DocumentNo, &invoice.CustomerID, &invoice.VATEnabled, &invoice.Notes, &invoice.Subtotal, &invoice.DiscountAmount, &invoice.VATAmount, &invoice.GrandTotal)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE documents
		SET status = 'Paid', paid_at = COALESCE(paid_at, now()), updated_at = now()
		WHERE id = $1 AND document_type = 'invoice'
	`, id); err != nil {
		return err
	}

	var receiptID int64
	err = tx.QueryRow(ctx, `
		SELECT id
		FROM documents
		WHERE document_type = 'receipt' AND source_document_id = $1
		ORDER BY id
		LIMIT 1
	`, id).Scan(&receiptID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if errors.Is(err, pgx.ErrNoRows) {
		issueDate := time.Now()
		documentNo, err := nextDocumentNo(ctx, tx, "receipt", issueDate)
		if err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `
			INSERT INTO documents (
				document_type,
				document_no,
				customer_id,
				invoice_no,
				issue_date,
				status,
				vat_enabled,
				notes,
				subtotal,
				discount_amount,
				vat_amount,
				grand_total,
				source_document_id
			)
			VALUES ('receipt', $1, $2, $3, $4, 'Issued', $5, $6, $7, $8, $9, $10, $11)
			RETURNING id
		`, documentNo, invoice.CustomerID, invoice.DocumentNo, issueDate, invoice.VATEnabled, invoice.Notes, invoice.Subtotal, invoice.DiscountAmount, invoice.VATAmount, invoice.GrandTotal, id).Scan(&receiptID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO document_items (document_id, product_id, description, quantity, unit_price, discount, total, sort_order)
			SELECT $1, product_id, description, quantity, unit_price, discount, total, sort_order
			FROM document_items
			WHERE document_id = $2
			ORDER BY sort_order, id
		`, receiptID, id); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (s *Store) ListReceipts(ctx context.Context) ([]models.Receipt, error) {
	rows, err := s.db.Query(ctx, receiptSelect()+` ORDER BY d.created_at DESC, d.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	receipts := make([]models.Receipt, 0)
	for rows.Next() {
		receipt, err := s.scanReceipt(ctx, rows)
		if err != nil {
			return nil, err
		}
		receipts = append(receipts, receipt)
	}
	return receipts, rows.Err()
}

func (s *Store) GetReceipt(ctx context.Context, id int64) (models.Receipt, error) {
	receipt, err := s.scanReceipt(ctx, s.db.QueryRow(ctx, receiptSelect()+` AND d.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Receipt{}, ErrNotFound
	}
	return receipt, err
}

func (s *Store) DashboardSummary(ctx context.Context) (models.DashboardSummary, error) {
	var summary models.DashboardSummary

	if err := s.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(grand_total), 0)
		FROM documents
		WHERE document_type = 'invoice'
			AND status <> 'Cancelled'
			AND issue_date >= date_trunc('month', CURRENT_DATE)::date
			AND issue_date < (date_trunc('month', CURRENT_DATE) + interval '1 month')::date
	`).Scan(&summary.MonthlyRevenue); err != nil {
		return models.DashboardSummary{}, err
	}

	if err := s.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(grand_total), 0)
		FROM documents
		WHERE document_type = 'invoice'
			AND status IN ('Unpaid', 'Overdue')
	`).Scan(&summary.UnpaidAmount); err != nil {
		return models.DashboardSummary{}, err
	}

	if err := s.db.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM documents
		WHERE document_type = 'invoice'
			AND status <> 'Cancelled'
			AND (status = 'Overdue' OR (status = 'Unpaid' AND due_date < CURRENT_DATE))
	`).Scan(&summary.OverdueInvoices); err != nil {
		return models.DashboardSummary{}, err
	}

	if err := s.db.QueryRow(ctx, `SELECT COUNT(*) FROM documents WHERE document_type = 'quotation'`).Scan(&summary.TotalQuotations); err != nil {
		return models.DashboardSummary{}, err
	}

	now := time.Now()
	summary.RevenueByMonth = make([]models.RevenuePoint, 0, 6)
	for i := 5; i >= 0; i-- {
		month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).AddDate(0, -i, 0)
		nextMonth := month.AddDate(0, 1, 0)
		var revenue float64
		if err := s.db.QueryRow(ctx, `
			SELECT COALESCE(SUM(grand_total), 0)
			FROM documents
			WHERE document_type = 'invoice'
				AND status <> 'Cancelled'
				AND issue_date >= $1
				AND issue_date < $2
		`, month, nextMonth).Scan(&revenue); err != nil {
			return models.DashboardSummary{}, err
		}
		summary.RevenueByMonth = append(summary.RevenueByMonth, models.RevenuePoint{
			Month:   month.Format("Jan"),
			Revenue: roundMoney(revenue),
		})
	}

	rows, err := s.db.Query(ctx, `
		SELECT d.id,
			d.document_no,
			CASE WHEN c.company_name <> '' THEN c.company_name ELSE c.name END AS customer_name,
			d.grand_total,
			d.status,
			d.created_at
		FROM documents d
		JOIN customers c ON c.id = d.customer_id
		WHERE d.document_type IN ('invoice', 'quotation')
		ORDER BY d.created_at DESC, d.id DESC
		LIMIT 5
	`)
	if err != nil {
		return models.DashboardSummary{}, err
	}
	defer rows.Close()

	summary.RecentDocuments = make([]models.RecentDocument, 0)
	for rows.Next() {
		var recent models.RecentDocument
		var createdAt time.Time
		if err := rows.Scan(&recent.ID, &recent.DocumentNo, &recent.CustomerName, &recent.TotalAmount, &recent.Status, &createdAt); err != nil {
			return models.DashboardSummary{}, err
		}
		recent.TotalAmount = roundMoney(recent.TotalAmount)
		recent.CreatedAt = formatTimestamp(createdAt)
		summary.RecentDocuments = append(summary.RecentDocuments, recent)
	}
	if err := rows.Err(); err != nil {
		return models.DashboardSummary{}, err
	}

	summary.MonthlyRevenue = roundMoney(summary.MonthlyRevenue)
	summary.UnpaidAmount = roundMoney(summary.UnpaidAmount)
	return summary, nil
}

func quotationSelect() string {
	return `
		SELECT d.id,
			d.document_no,
			d.issue_date,
			d.expiry_date,
			d.status,
			d.vat_enabled,
			d.notes,
			d.subtotal,
			d.discount_amount,
			d.vat_amount,
			d.grand_total,
			d.created_at,
			c.id,
			c.name,
			c.company_name,
			c.email,
			c.phone,
			c.address,
			c.tax_id,
			c.contact_person
		FROM documents d
		JOIN customers c ON c.id = d.customer_id
		WHERE d.document_type = 'quotation'
	`
}

func invoiceSelect() string {
	return `
		SELECT d.id,
			d.document_no,
			d.issue_date,
			d.due_date,
			d.paid_at,
			d.status,
			d.vat_enabled,
			d.notes,
			d.subtotal,
			d.discount_amount,
			d.vat_amount,
			d.grand_total,
			d.created_at,
			c.id,
			c.name,
			c.company_name,
			c.email,
			c.phone,
			c.address,
			c.tax_id,
			c.contact_person
		FROM documents d
		JOIN customers c ON c.id = d.customer_id
		WHERE d.document_type = 'invoice'
	`
}

func receiptSelect() string {
	return `
		SELECT d.id,
			d.document_no,
			d.invoice_no,
			d.issue_date,
			d.status,
			d.subtotal,
			d.discount_amount,
			d.vat_amount,
			d.grand_total,
			d.created_at,
			c.id,
			c.name,
			c.company_name,
			c.email,
			c.phone,
			c.address,
			c.tax_id,
			c.contact_person
		FROM documents d
		JOIN customers c ON c.id = d.customer_id
		WHERE d.document_type = 'receipt'
	`
}

func (s *Store) scanQuotation(ctx context.Context, row scanner) (models.Quotation, error) {
	var quotation models.Quotation
	var issueDate time.Time
	var expiryDate time.Time
	var createdAt time.Time
	var customer models.Customer

	err := row.Scan(
		&quotation.ID,
		&quotation.DocumentNo,
		&issueDate,
		&expiryDate,
		&quotation.Status,
		&quotation.VATEnabled,
		&quotation.Notes,
		&quotation.Subtotal,
		&quotation.DiscountAmount,
		&quotation.VATAmount,
		&quotation.GrandTotal,
		&createdAt,
		&customer.ID,
		&customer.Name,
		&customer.CompanyName,
		&customer.Email,
		&customer.Phone,
		&customer.Address,
		&customer.TaxID,
		&customer.ContactPerson,
	)
	if err != nil {
		return models.Quotation{}, err
	}

	quotation.IssueDate = formatDate(issueDate)
	quotation.ExpiryDate = formatDate(expiryDate)
	quotation.CreatedAt = formatTimestamp(createdAt)
	quotation.Customer = customer
	quotation.Items, err = loadItems(ctx, s.db, quotation.ID)
	if err != nil {
		return models.Quotation{}, err
	}
	return quotation, nil
}

func (s *Store) scanInvoice(ctx context.Context, row scanner) (models.Invoice, error) {
	var invoice models.Invoice
	var issueDate time.Time
	var dueDate time.Time
	var paidAt sql.NullTime
	var createdAt time.Time
	var customer models.Customer

	err := row.Scan(
		&invoice.ID,
		&invoice.DocumentNo,
		&issueDate,
		&dueDate,
		&paidAt,
		&invoice.Status,
		&invoice.VATEnabled,
		&invoice.Notes,
		&invoice.Subtotal,
		&invoice.DiscountAmount,
		&invoice.VATAmount,
		&invoice.GrandTotal,
		&createdAt,
		&customer.ID,
		&customer.Name,
		&customer.CompanyName,
		&customer.Email,
		&customer.Phone,
		&customer.Address,
		&customer.TaxID,
		&customer.ContactPerson,
	)
	if err != nil {
		return models.Invoice{}, err
	}

	invoice.IssueDate = formatDate(issueDate)
	invoice.DueDate = formatDate(dueDate)
	if paidAt.Valid {
		invoice.PaidAt = formatTimestamp(paidAt.Time)
	}
	invoice.CreatedAt = formatTimestamp(createdAt)
	invoice.Customer = customer
	invoice.Items, err = loadItems(ctx, s.db, invoice.ID)
	if err != nil {
		return models.Invoice{}, err
	}
	return invoice, nil
}

func (s *Store) scanReceipt(ctx context.Context, row scanner) (models.Receipt, error) {
	var receipt models.Receipt
	var issueDate time.Time
	var createdAt time.Time
	var customer models.Customer

	err := row.Scan(
		&receipt.ID,
		&receipt.DocumentNo,
		&receipt.InvoiceNo,
		&issueDate,
		&receipt.Status,
		&receipt.Subtotal,
		&receipt.DiscountAmount,
		&receipt.VATAmount,
		&receipt.GrandTotal,
		&createdAt,
		&customer.ID,
		&customer.Name,
		&customer.CompanyName,
		&customer.Email,
		&customer.Phone,
		&customer.Address,
		&customer.TaxID,
		&customer.ContactPerson,
	)
	if err != nil {
		return models.Receipt{}, err
	}

	receipt.IssueDate = formatDate(issueDate)
	receipt.CreatedAt = formatTimestamp(createdAt)
	receipt.Customer = customer
	receipt.Items, err = loadItems(ctx, s.db, receipt.ID)
	if err != nil {
		return models.Receipt{}, err
	}
	return receipt, nil
}

func loadItems(ctx context.Context, db runner, documentID int64) ([]models.DocumentItem, error) {
	rows, err := db.Query(ctx, `
		SELECT id, product_id, description, quantity, unit_price, discount, total
		FROM document_items
		WHERE document_id = $1
		ORDER BY sort_order, id
	`, documentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.DocumentItem, 0)
	for rows.Next() {
		var item models.DocumentItem
		var productID sql.NullInt64
		if err := rows.Scan(&item.ID, &productID, &item.Description, &item.Quantity, &item.UnitPrice, &item.Discount, &item.Total); err != nil {
			return nil, err
		}
		if productID.Valid {
			value := productID.Int64
			item.ProductID = &value
		}
		item.Quantity = roundMoney(item.Quantity)
		item.UnitPrice = roundMoney(item.UnitPrice)
		item.Discount = roundMoney(item.Discount)
		item.Total = roundMoney(item.Total)
		items = append(items, item)
	}
	return items, rows.Err()
}

func insertDocumentItems(ctx context.Context, db runner, documentID int64, items []models.CreateDocumentItemPayload) error {
	for index, item := range items {
		lineTotal := roundMoney(math.Max(0, item.Quantity*item.UnitPrice-item.Discount))
		var productID any
		if item.ProductID != nil && *item.ProductID > 0 {
			productID = *item.ProductID
		}
		if _, err := db.Exec(ctx, `
			INSERT INTO document_items (document_id, product_id, description, quantity, unit_price, discount, total, sort_order)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`, documentID, productID, clean(item.Description), roundMoney(item.Quantity), roundMoney(item.UnitPrice), roundMoney(item.Discount), lineTotal, index+1); err != nil {
			return err
		}
	}
	return nil
}

func nextDocumentNo(ctx context.Context, db runner, documentType string, issueDate time.Time) (string, error) {
	prefix, err := documentPrefix(ctx, db, documentType)
	if err != nil {
		return "", err
	}

	year := issueDate.Year()
	var next int
	if err := db.QueryRow(ctx, `
		SELECT COALESCE(MAX(CAST(SUBSTRING(document_no FROM '[0-9]+$') AS INTEGER)), 0) + 1
		FROM documents
		WHERE document_no LIKE $1
	`, fmt.Sprintf("%s-%d-%%", prefix, year)).Scan(&next); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-%d-%04d", prefix, year, next), nil
}

func documentPrefix(ctx context.Context, db runner, documentType string) (string, error) {
	var quotationPrefix string
	var invoicePrefix string
	var receiptPrefix string
	err := db.QueryRow(ctx, `
		SELECT quotation_prefix, invoice_prefix, receipt_prefix
		FROM business_settings
		WHERE id = 1
	`).Scan(&quotationPrefix, &invoicePrefix, &receiptPrefix)
	if errors.Is(err, pgx.ErrNoRows) {
		switch documentType {
		case "quotation":
			return "QT", nil
		case "invoice":
			return "INV", nil
		case "receipt":
			return "RC", nil
		default:
			return "", invalidf("unsupported document type")
		}
	}
	if err != nil {
		return "", err
	}

	switch documentType {
	case "quotation":
		return prefixOrDefault(quotationPrefix, "QT"), nil
	case "invoice":
		return prefixOrDefault(invoicePrefix, "INV"), nil
	case "receipt":
		return prefixOrDefault(receiptPrefix, "RC"), nil
	default:
		return "", invalidf("unsupported document type")
	}
}

func calculateTotals(documentDiscount float64, vatEnabled bool, items []models.CreateDocumentItemPayload) models.DocumentTotals {
	var subtotal float64
	var itemDiscount float64
	for _, item := range items {
		subtotal += item.Quantity * item.UnitPrice
		itemDiscount += item.Discount
	}

	totalDiscount := documentDiscount + itemDiscount
	taxable := math.Max(0, subtotal-totalDiscount)
	vatAmount := 0.0
	if vatEnabled {
		vatAmount = taxable * 0.07
	}

	return models.DocumentTotals{
		Subtotal:       roundMoney(subtotal),
		DiscountAmount: roundMoney(totalDiscount),
		VATAmount:      roundMoney(vatAmount),
		GrandTotal:     roundMoney(taxable + vatAmount),
	}
}

func validateCreateItems(items []models.CreateDocumentItemPayload) error {
	if len(items) == 0 {
		return invalidf("at least one item is required")
	}
	for index, item := range items {
		if strings.TrimSpace(item.Description) == "" {
			return invalidf("item %d description is required", index+1)
		}
		if item.Quantity <= 0 {
			return invalidf("item %d quantity must be greater than zero", index+1)
		}
		if item.UnitPrice < 0 {
			return invalidf("item %d unit price cannot be negative", index+1)
		}
		if item.Discount < 0 {
			return invalidf("item %d discount cannot be negative", index+1)
		}
	}
	return nil
}

func allowedStatus(value string, statuses ...string) bool {
	for _, status := range statuses {
		if value == status {
			return true
		}
	}
	return false
}

func parseDate(field, value string) (time.Time, error) {
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, invalidf("%s must use YYYY-MM-DD", field)
	}
	return parsed, nil
}

func formatDate(value time.Time) string {
	return value.Format("2006-01-02")
}

func formatTimestamp(value time.Time) string {
	return value.UTC().Format(time.RFC3339Nano)
}

func roundMoney(value float64) float64 {
	return math.Round(value*100) / 100
}

func clean(value string) string {
	return strings.TrimSpace(value)
}

func prefixOrDefault(value, fallback string) string {
	value = strings.ToUpper(strings.TrimSpace(value))
	if value == "" {
		return fallback
	}
	return value
}
