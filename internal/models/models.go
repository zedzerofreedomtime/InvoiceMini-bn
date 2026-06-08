package models

type AuthUser struct {
	ID       int64  `json:"id"`
	FullName string `json:"fullName"`
	Email    string `json:"email"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string   `json:"token"`
	User  AuthUser `json:"user"`
}

type User struct {
	ID           int64
	FullName     string
	Email        string
	PasswordHash string
}

type Customer struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	CompanyName   string `json:"companyName,omitempty"`
	Email         string `json:"email,omitempty"`
	Phone         string `json:"phone,omitempty"`
	Address       string `json:"address,omitempty"`
	TaxID         string `json:"taxId,omitempty"`
	ContactPerson string `json:"contactPerson,omitempty"`
}

type Product struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description,omitempty"`
	UnitPrice   float64 `json:"unitPrice"`
	Unit        string  `json:"unit"`
	Category    string  `json:"category,omitempty"`
}

type DocumentItem struct {
	ID          int64   `json:"id,omitempty"`
	ProductID   *int64  `json:"productId,omitempty"`
	Description string  `json:"description"`
	Quantity    float64 `json:"quantity"`
	UnitPrice   float64 `json:"unitPrice"`
	Discount    float64 `json:"discount"`
	Total       float64 `json:"total"`
}

type DocumentTotals struct {
	Subtotal       float64 `json:"subtotal"`
	DiscountAmount float64 `json:"discountAmount"`
	VATAmount      float64 `json:"vatAmount"`
	GrandTotal     float64 `json:"grandTotal"`
}

type Quotation struct {
	DocumentTotals
	ID         int64          `json:"id"`
	DocumentNo string         `json:"documentNo"`
	Customer   Customer       `json:"customer"`
	IssueDate  string         `json:"issueDate"`
	ExpiryDate string         `json:"expiryDate"`
	Status     string         `json:"status"`
	VATEnabled bool           `json:"vatEnabled"`
	Notes      string         `json:"notes,omitempty"`
	Items      []DocumentItem `json:"items"`
	CreatedAt  string         `json:"createdAt"`
}

type Invoice struct {
	DocumentTotals
	ID         int64          `json:"id"`
	DocumentNo string         `json:"documentNo"`
	Customer   Customer       `json:"customer"`
	IssueDate  string         `json:"issueDate"`
	DueDate    string         `json:"dueDate"`
	PaidAt     string         `json:"paidAt,omitempty"`
	Status     string         `json:"status"`
	VATEnabled bool           `json:"vatEnabled"`
	Notes      string         `json:"notes,omitempty"`
	Items      []DocumentItem `json:"items"`
	CreatedAt  string         `json:"createdAt"`
}

type Receipt struct {
	DocumentTotals
	ID         int64          `json:"id"`
	DocumentNo string         `json:"documentNo"`
	InvoiceNo  string         `json:"invoiceNo"`
	Customer   Customer       `json:"customer"`
	IssueDate  string         `json:"issueDate"`
	Status     string         `json:"status"`
	Items      []DocumentItem `json:"items"`
	CreatedAt  string         `json:"createdAt"`
}

type CreateDocumentItemPayload struct {
	ProductID   *int64  `json:"productId,omitempty"`
	Description string  `json:"description"`
	Quantity    float64 `json:"quantity"`
	UnitPrice   float64 `json:"unitPrice"`
	Discount    float64 `json:"discount"`
}

type CreateQuotationPayload struct {
	CustomerID     int64                       `json:"customerId"`
	IssueDate      string                      `json:"issueDate"`
	ExpiryDate     string                      `json:"expiryDate"`
	VATEnabled     bool                        `json:"vatEnabled"`
	DiscountAmount float64                     `json:"discountAmount"`
	Notes          string                      `json:"notes,omitempty"`
	Items          []CreateDocumentItemPayload `json:"items"`
}

type StatusPayload struct {
	Status string `json:"status"`
}

type BusinessSettings struct {
	BusinessName    string `json:"businessName"`
	LogoURL         string `json:"logoUrl,omitempty"`
	Address         string `json:"address"`
	Phone           string `json:"phone"`
	TaxID           string `json:"taxId"`
	QuotationPrefix string `json:"quotationPrefix"`
	InvoicePrefix   string `json:"invoicePrefix"`
	ReceiptPrefix   string `json:"receiptPrefix"`
}

type RecentDocument struct {
	ID           int64   `json:"id"`
	DocumentNo   string  `json:"documentNo"`
	CustomerName string  `json:"customerName"`
	TotalAmount  float64 `json:"totalAmount"`
	Status       string  `json:"status"`
	CreatedAt    string  `json:"createdAt"`
}

type RevenuePoint struct {
	Month   string  `json:"month"`
	Revenue float64 `json:"revenue"`
}

type DashboardSummary struct {
	MonthlyRevenue  float64          `json:"monthlyRevenue"`
	UnpaidAmount    float64          `json:"unpaidAmount"`
	OverdueInvoices int64            `json:"overdueInvoices"`
	TotalQuotations int64            `json:"totalQuotations"`
	RevenueByMonth  []RevenuePoint   `json:"revenueByMonth"`
	RecentDocuments []RecentDocument `json:"recentDocuments"`
}
