package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"

	"github.com/zedzerofreedomtime/InvoiceMini-bn/internal/config"
	"github.com/zedzerofreedomtime/InvoiceMini-bn/internal/models"
	"github.com/zedzerofreedomtime/InvoiceMini-bn/internal/pdf"
	"github.com/zedzerofreedomtime/InvoiceMini-bn/internal/store"
)

const dashboardCacheKey = "dashboard:summary"

type Server struct {
	cfg    config.Config
	store  *store.Store
	redis  *redis.Client
	router *gin.Engine
}

func NewServer(cfg config.Config, dataStore *store.Store, redisClient *redis.Client) *Server {
	gin.SetMode(gin.ReleaseMode)

	server := &Server{
		cfg:   cfg,
		store: dataStore,
		redis: redisClient,
	}

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.FrontendOrigins,
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Disposition"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	_ = router.SetTrustedProxies(nil)

	router.GET("/healthz", server.health)

	api := router.Group("/api")
	api.GET("/health", server.health)
	api.POST("/auth/login", server.login)

	api.GET("/dashboard/summary", server.dashboardSummary)

	api.GET("/customers", server.listCustomers)
	api.POST("/customers", server.createCustomer)
	api.GET("/customers/:id", server.getCustomer)
	api.PUT("/customers/:id", server.updateCustomer)
	api.DELETE("/customers/:id", server.deleteCustomer)

	api.GET("/products", server.listProducts)
	api.POST("/products", server.createProduct)
	api.PUT("/products/:id", server.updateProduct)
	api.DELETE("/products/:id", server.deleteProduct)

	api.GET("/settings/business", server.getBusinessSettings)
	api.PUT("/settings/business", server.updateBusinessSettings)

	api.GET("/quotations", server.listQuotations)
	api.POST("/quotations", server.createQuotation)
	api.GET("/quotations/:id", server.getQuotation)
	api.PUT("/quotations/:id/status", server.updateQuotationStatus)
	api.POST("/quotations/:id/convert-to-invoice", server.convertQuotationToInvoice)
	api.GET("/quotations/:id/pdf", server.quotationPDF)

	api.GET("/invoices", server.listInvoices)
	api.GET("/invoices/:id", server.getInvoice)
	api.PUT("/invoices/:id/status", server.updateInvoiceStatus)
	api.POST("/invoices/:id/pay", server.payInvoice)
	api.GET("/invoices/:id/pdf", server.invoicePDF)

	api.GET("/receipts", server.listReceipts)
	api.GET("/receipts/:id", server.getReceipt)
	api.GET("/receipts/:id/pdf", server.receiptPDF)

	server.router = router
	return server
}

func (s *Server) Router() http.Handler {
	return s.router
}

func (s *Server) health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	body := gin.H{
		"status":   "ok",
		"database": "ok",
		"redis":    "ok",
	}
	status := http.StatusOK

	if err := s.store.Ping(ctx); err != nil {
		body["status"] = "degraded"
		body["database"] = err.Error()
		status = http.StatusServiceUnavailable
	}
	if err := s.redis.Ping(ctx).Err(); err != nil {
		body["status"] = "degraded"
		body["redis"] = err.Error()
		status = http.StatusServiceUnavailable
	}

	c.JSON(status, body)
}

func (s *Server) login(c *gin.Context) {
	var request models.LoginRequest
	if !bindJSON(c, &request) {
		return
	}

	email := strings.ToLower(strings.TrimSpace(request.Email))
	password := request.Password
	if email == "" || strings.TrimSpace(password) == "" {
		errorJSON(c, http.StatusBadRequest, "email and password are required")
		return
	}

	user, found, err := s.store.FindUserByEmail(c.Request.Context(), email)
	if err != nil {
		s.handleError(c, err)
		return
	}

	if !found {
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			s.handleError(c, err)
			return
		}
		user, err = s.store.CreateUser(c.Request.Context(), displayNameFromEmail(email), email, string(hash))
		if err != nil {
			s.handleError(c, err)
			return
		}
	} else if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		errorJSON(c, http.StatusUnauthorized, "invalid email or password")
		return
	}

	token, err := s.signToken(user)
	if err != nil {
		s.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, models.LoginResponse{
		Token: token,
		User: models.AuthUser{
			ID:       user.ID,
			FullName: user.FullName,
			Email:    user.Email,
		},
	})
}

func (s *Server) signToken(user models.User) (string, error) {
	claims := jwt.MapClaims{
		"sub":   strconv.FormatInt(user.ID, 10),
		"email": user.Email,
		"name":  user.FullName,
		"exp":   time.Now().Add(7 * 24 * time.Hour).Unix(),
		"iat":   time.Now().Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.cfg.JWTSecret))
}

func (s *Server) dashboardSummary(c *gin.Context) {
	if cached, err := s.redis.Get(c.Request.Context(), dashboardCacheKey).Result(); err == nil {
		c.Data(http.StatusOK, "application/json; charset=utf-8", []byte(cached))
		return
	} else if err != nil && !errors.Is(err, redis.Nil) {
		log.Printf("dashboard cache read: %v", err)
	}

	summary, err := s.store.DashboardSummary(c.Request.Context())
	if err != nil {
		s.handleError(c, err)
		return
	}

	bytes, err := json.Marshal(summary)
	if err == nil {
		if err := s.redis.Set(c.Request.Context(), dashboardCacheKey, bytes, s.cfg.CacheTTL).Err(); err != nil {
			log.Printf("dashboard cache write: %v", err)
		}
	}

	c.JSON(http.StatusOK, summary)
}

func (s *Server) listCustomers(c *gin.Context) {
	customers, err := s.store.ListCustomers(c.Request.Context())
	if err != nil {
		s.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, customers)
}

func (s *Server) getCustomer(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	customer, err := s.store.GetCustomer(c.Request.Context(), id)
	if err != nil {
		s.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, customer)
}

func (s *Server) createCustomer(c *gin.Context) {
	var payload models.Customer
	if !bindJSON(c, &payload) {
		return
	}
	customer, err := s.store.CreateCustomer(c.Request.Context(), payload)
	if err != nil {
		s.handleError(c, err)
		return
	}
	s.invalidateDashboard(c.Request.Context())
	c.JSON(http.StatusCreated, customer)
}

func (s *Server) updateCustomer(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var payload models.Customer
	if !bindJSON(c, &payload) {
		return
	}
	customer, err := s.store.UpdateCustomer(c.Request.Context(), id, payload)
	if err != nil {
		s.handleError(c, err)
		return
	}
	s.invalidateDashboard(c.Request.Context())
	c.JSON(http.StatusOK, customer)
}

func (s *Server) deleteCustomer(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := s.store.DeleteCustomer(c.Request.Context(), id); err != nil {
		s.handleError(c, err)
		return
	}
	s.invalidateDashboard(c.Request.Context())
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (s *Server) listProducts(c *gin.Context) {
	products, err := s.store.ListProducts(c.Request.Context())
	if err != nil {
		s.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, products)
}

func (s *Server) createProduct(c *gin.Context) {
	var payload models.Product
	if !bindJSON(c, &payload) {
		return
	}
	product, err := s.store.CreateProduct(c.Request.Context(), payload)
	if err != nil {
		s.handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, product)
}

func (s *Server) updateProduct(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var payload models.Product
	if !bindJSON(c, &payload) {
		return
	}
	product, err := s.store.UpdateProduct(c.Request.Context(), id, payload)
	if err != nil {
		s.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, product)
}

func (s *Server) deleteProduct(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := s.store.DeleteProduct(c.Request.Context(), id); err != nil {
		s.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (s *Server) getBusinessSettings(c *gin.Context) {
	settings, err := s.store.GetBusinessSettings(c.Request.Context())
	if err != nil {
		s.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, settings)
}

func (s *Server) updateBusinessSettings(c *gin.Context) {
	var payload models.BusinessSettings
	if !bindJSON(c, &payload) {
		return
	}
	settings, err := s.store.UpdateBusinessSettings(c.Request.Context(), payload)
	if err != nil {
		s.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, settings)
}

func (s *Server) listQuotations(c *gin.Context) {
	quotations, err := s.store.ListQuotations(c.Request.Context())
	if err != nil {
		s.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, quotations)
}

func (s *Server) getQuotation(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	quotation, err := s.store.GetQuotation(c.Request.Context(), id)
	if err != nil {
		s.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, quotation)
}

func (s *Server) createQuotation(c *gin.Context) {
	var payload models.CreateQuotationPayload
	if !bindJSON(c, &payload) {
		return
	}
	quotation, err := s.store.CreateQuotation(c.Request.Context(), payload)
	if err != nil {
		s.handleError(c, err)
		return
	}
	s.invalidateDashboard(c.Request.Context())
	c.JSON(http.StatusCreated, quotation)
}

func (s *Server) updateQuotationStatus(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var payload models.StatusPayload
	if !bindJSON(c, &payload) {
		return
	}
	if err := s.store.UpdateQuotationStatus(c.Request.Context(), id, payload.Status); err != nil {
		s.handleError(c, err)
		return
	}
	s.invalidateDashboard(c.Request.Context())
	c.JSON(http.StatusOK, gin.H{"success": true, "status": payload.Status})
}

func (s *Server) convertQuotationToInvoice(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	invoiceID, err := s.store.ConvertQuotationToInvoice(c.Request.Context(), id)
	if err != nil {
		s.handleError(c, err)
		return
	}
	s.invalidateDashboard(c.Request.Context())
	c.JSON(http.StatusOK, gin.H{"invoiceId": invoiceID})
}

func (s *Server) listInvoices(c *gin.Context) {
	invoices, err := s.store.ListInvoices(c.Request.Context())
	if err != nil {
		s.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, invoices)
}

func (s *Server) getInvoice(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	invoice, err := s.store.GetInvoice(c.Request.Context(), id)
	if err != nil {
		s.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, invoice)
}

func (s *Server) updateInvoiceStatus(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var payload models.StatusPayload
	if !bindJSON(c, &payload) {
		return
	}
	if err := s.store.UpdateInvoiceStatus(c.Request.Context(), id, payload.Status); err != nil {
		s.handleError(c, err)
		return
	}
	s.invalidateDashboard(c.Request.Context())
	c.JSON(http.StatusOK, gin.H{"success": true, "status": payload.Status})
}

func (s *Server) payInvoice(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := s.store.PayInvoice(c.Request.Context(), id); err != nil {
		s.handleError(c, err)
		return
	}
	s.invalidateDashboard(c.Request.Context())
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (s *Server) listReceipts(c *gin.Context) {
	receipts, err := s.store.ListReceipts(c.Request.Context())
	if err != nil {
		s.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, receipts)
}

func (s *Server) getReceipt(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	receipt, err := s.store.GetReceipt(c.Request.Context(), id)
	if err != nil {
		s.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, receipt)
}

func (s *Server) quotationPDF(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	quotation, err := s.store.GetQuotation(c.Request.Context(), id)
	if err != nil {
		s.handleError(c, err)
		return
	}
	lines := []string{
		"Type: Quotation",
		"Document No: " + quotation.DocumentNo,
		"Customer: " + customerName(quotation.Customer),
		"Status: " + quotation.Status,
		"Issue Date: " + quotation.IssueDate,
		"Expiry Date: " + quotation.ExpiryDate,
		fmt.Sprintf("Grand Total: %.2f", quotation.GrandTotal),
	}
	lines = append(lines, itemLines(quotation.Items)...)
	writePDF(c, quotation.DocumentNo, lines)
}

func (s *Server) invoicePDF(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	invoice, err := s.store.GetInvoice(c.Request.Context(), id)
	if err != nil {
		s.handleError(c, err)
		return
	}
	lines := []string{
		"Type: Invoice",
		"Document No: " + invoice.DocumentNo,
		"Customer: " + customerName(invoice.Customer),
		"Status: " + invoice.Status,
		"Issue Date: " + invoice.IssueDate,
		"Due Date: " + invoice.DueDate,
		fmt.Sprintf("Grand Total: %.2f", invoice.GrandTotal),
	}
	lines = append(lines, itemLines(invoice.Items)...)
	writePDF(c, invoice.DocumentNo, lines)
}

func (s *Server) receiptPDF(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	receipt, err := s.store.GetReceipt(c.Request.Context(), id)
	if err != nil {
		s.handleError(c, err)
		return
	}
	lines := []string{
		"Type: Receipt",
		"Document No: " + receipt.DocumentNo,
		"Invoice No: " + receipt.InvoiceNo,
		"Customer: " + customerName(receipt.Customer),
		"Status: " + receipt.Status,
		"Issue Date: " + receipt.IssueDate,
		fmt.Sprintf("Grand Total: %.2f", receipt.GrandTotal),
	}
	lines = append(lines, itemLines(receipt.Items)...)
	writePDF(c, receipt.DocumentNo, lines)
}

func (s *Server) invalidateDashboard(ctx context.Context) {
	if err := s.redis.Del(ctx, dashboardCacheKey).Err(); err != nil {
		log.Printf("dashboard cache invalidate: %v", err)
	}
}

func (s *Server) handleError(c *gin.Context, err error) {
	switch {
	case store.IsInvalidInput(err):
		errorJSON(c, http.StatusBadRequest, err.Error())
	case store.IsNotFound(err):
		errorJSON(c, http.StatusNotFound, "not found")
	case store.IsConflict(err):
		errorJSON(c, http.StatusConflict, err.Error())
	default:
		log.Printf("request error: %v", err)
		errorJSON(c, http.StatusInternalServerError, "internal server error")
	}
}

func bindJSON(c *gin.Context, target any) bool {
	if err := c.ShouldBindJSON(target); err != nil {
		errorJSON(c, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

func parseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		errorJSON(c, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return id, true
}

func errorJSON(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}

func displayNameFromEmail(email string) string {
	local, _, found := strings.Cut(email, "@")
	if !found || strings.TrimSpace(local) == "" {
		return "InvoiceMini User"
	}
	return strings.ReplaceAll(local, ".", " ")
}

func customerName(customer models.Customer) string {
	if customer.CompanyName != "" {
		return customer.CompanyName
	}
	return customer.Name
}

func itemLines(items []models.DocumentItem) []string {
	lines := make([]string, 0, len(items)+1)
	lines = append(lines, "Items:")
	for _, item := range items {
		lines = append(lines, fmt.Sprintf("- %s x %.2f @ %.2f = %.2f", item.Description, item.Quantity, item.UnitPrice, item.Total))
	}
	return lines
}

func writePDF(c *gin.Context, documentNo string, lines []string) {
	c.Header("Content-Disposition", `inline; filename="`+pdf.Filename(documentNo)+`"`)
	c.Data(http.StatusOK, "application/pdf", pdf.Build(documentNo, lines))
}
