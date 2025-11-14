package validator

import (
	"testing"
)

// Test struct for validation
type TestArticle struct {
	Title   string `validate:"required,min=3,max=200"`
	Content string `validate:"required,min=10"`
	Author  string `validate:"required,email"`
	Status  string `validate:"required,article_status"`
}

type TestItem struct {
	Name        string  `validate:"required,min=2,max=100"`
	Description string  `validate:"max=500"`
	Price       float64 `validate:"required,gte=0,lte=1000000"`
	Quantity    int     `validate:"gte=0,lte=100000"`
}

func TestNew(t *testing.T) {
	v := New()
	if v == nil {
		t.Fatal("Expected validator to be created, got nil")
	}
	if v.validate == nil {
		t.Fatal("Expected validator.validate to be initialized, got nil")
	}
}

func TestValidateStruct_ValidArticle(t *testing.T) {
	v := New()
	article := TestArticle{
		Title:   "Test Article Title",
		Content: "This is a test article content that is long enough",
		Author:  "test@example.com",
		Status:  "draft",
	}

	err := v.ValidateStruct(article)
	if err != nil {
		t.Fatalf("Expected no validation error for valid article, got: %v", err)
	}
}

func TestValidateStruct_InvalidArticle_RequiredFields(t *testing.T) {
	v := New()
	article := TestArticle{
		Title: "",
	}

	err := v.ValidateStruct(article)
	if err == nil {
		t.Fatal("Expected validation error for invalid article, got nil")
	}

	valErrs, ok := err.(*ValidationErrors)
	if !ok {
		t.Fatalf("Expected ValidationErrors type, got: %T", err)
	}

	if len(valErrs.Details) == 0 {
		t.Fatal("Expected validation error details, got empty slice")
	}
}

func TestValidateStruct_InvalidArticle_MinLength(t *testing.T) {
	v := New()
	article := TestArticle{
		Title:   "AB",
		Content: "This is a test article content that is long enough",
		Author:  "test@example.com",
		Status:  "draft",
	}

	err := v.ValidateStruct(article)
	if err == nil {
		t.Fatal("Expected validation error for title too short, got nil")
	}

	valErrs, ok := err.(*ValidationErrors)
	if !ok {
		t.Fatalf("Expected ValidationErrors type, got: %T", err)
	}

	found := false
	for _, detail := range valErrs.Details {
		if detail.Field == "title" {
			found = true
			break
		}
	}

	if !found {
		t.Fatal("Expected validation error for 'title' field")
	}
}

func TestValidateStruct_InvalidArticle_Email(t *testing.T) {
	v := New()
	article := TestArticle{
		Title:   "Test Article",
		Content: "This is a test article content that is long enough",
		Author:  "not-an-email",
		Status:  "draft",
	}

	err := v.ValidateStruct(article)
	if err == nil {
		t.Fatal("Expected validation error for invalid email, got nil")
	}
}

func TestValidateStruct_InvalidArticle_Status(t *testing.T) {
	v := New()
	article := TestArticle{
		Title:   "Test Article",
		Content: "This is a test article content that is long enough",
		Author:  "test@example.com",
		Status:  "invalid_status",
	}

	err := v.ValidateStruct(article)
	if err == nil {
		t.Fatal("Expected validation error for invalid status, got nil")
	}

	valErrs, ok := err.(*ValidationErrors)
	if !ok {
		t.Fatalf("Expected ValidationErrors type, got: %T", err)
	}

	found := false
	for _, detail := range valErrs.Details {
		if detail.Field == "status" {
			found = true
			break
		}
	}

	if !found {
		t.Fatal("Expected validation error for 'status' field")
	}
}

func TestValidateStruct_ValidItem(t *testing.T) {
	v := New()
	item := TestItem{
		Name:        "Test Item",
		Description: "This is a test item description",
		Price:       99.99,
		Quantity:    10,
	}

	err := v.ValidateStruct(item)
	if err != nil {
		t.Fatalf("Expected no validation error for valid item, got: %v", err)
	}
}

func TestValidateStruct_InvalidItem_PriceNegative(t *testing.T) {
	v := New()
	item := TestItem{
		Name:        "Test Item",
		Description: "This is a test item description",
		Price:       -10.00,
		Quantity:    10,
	}

	err := v.ValidateStruct(item)
	if err == nil {
		t.Fatal("Expected validation error for negative price, got nil")
	}
}

func TestValidateStruct_InvalidItem_PriceTooHigh(t *testing.T) {
	v := New()
	item := TestItem{
		Name:        "Test Item",
		Description: "This is a test item description",
		Price:       2000000.00,
		Quantity:    10,
	}

	err := v.ValidateStruct(item)
	if err == nil {
		t.Fatal("Expected validation error for price too high, got nil")
	}
}

func TestValidateStruct_InvalidItem_QuantityNegative(t *testing.T) {
	v := New()
	item := TestItem{
		Name:        "Test Item",
		Description: "This is a test item description",
		Price:       99.99,
		Quantity:    -5,
	}

	err := v.ValidateStruct(item)
	if err == nil {
		t.Fatal("Expected validation error for negative quantity, got nil")
	}
}

func TestValidateArticleStatus(t *testing.T) {
	v := New()

	tests := []struct {
		status string
		valid  bool
	}{
		{"draft", true},
		{"published", true},
		{"archived", true},
		{"invalid", false},
		{"DRAFT", false},
		{"", false},
	}

	for _, tt := range tests {
		article := TestArticle{
			Title:   "Test",
			Content: "Test content that is long enough",
			Author:  "test@example.com",
			Status:  tt.status,
		}

		err := v.ValidateStruct(article)
		if tt.valid && err != nil {
			t.Errorf("Expected status '%s' to be valid, got error: %v", tt.status, err)
		}
		if !tt.valid && err == nil {
			t.Errorf("Expected status '%s' to be invalid, got no error", tt.status)
		}
	}
}

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		email string
		valid bool
	}{
		{"test@example.com", true},
		{"user.name@example.co.uk", true},
		{"user+tag@example.com", true},
		{"invalid-email", false},
		{"@example.com", false},
		{"user@", false},
		{"", false},
	}

	for _, tt := range tests {
		result := ValidateEmail(tt.email)
		if result != tt.valid {
			t.Errorf("ValidateEmail(%q) = %v, want %v", tt.email, result, tt.valid)
		}
	}
}

func TestValidateURL(t *testing.T) {
	tests := []struct {
		url   string
		valid bool
	}{
		{"http://example.com", true},
		{"https://example.com", true},
		{"https://example.com/path", true},
		{"https://example.com/path?query=1", true},
		{"invalid-url", false},
		{"ftp://example.com", false},
		{"", false},
	}

	for _, tt := range tests {
		result := ValidateURL(tt.url)
		if result != tt.valid {
			t.Errorf("ValidateURL(%q) = %v, want %v", tt.url, result, tt.valid)
		}
	}
}

func TestValidatePhoneNumber(t *testing.T) {
	tests := []struct {
		phone string
		valid bool
	}{
		{"+1234567890", true},
		{"+12345678901234", true},
		{"1234567890", true},
		{"+0123456789", false},
		{"abc1234567", false},
		{"", false},
	}

	for _, tt := range tests {
		result := ValidatePhoneNumber(tt.phone)
		if result != tt.valid {
			t.Errorf("ValidatePhoneNumber(%q) = %v, want %v", tt.phone, result, tt.valid)
		}
	}
}

func TestValidatePasswordStrength(t *testing.T) {
	tests := []struct {
		password string
		valid    bool
		message  string
	}{
		{"Password123", true, ""},
		{"pass", false, "Password must be at least 8 characters long"},
		{"password123", false, "Password must contain at least one uppercase letter"},
		{"PASSWORD123", false, "Password must contain at least one lowercase letter"},
		{"PasswordABC", false, "Password must contain at least one number"},
		{"", false, "Password must be at least 8 characters long"},
	}

	for _, tt := range tests {
		valid, message := ValidatePasswordStrength(tt.password)
		if valid != tt.valid {
			t.Errorf("ValidatePasswordStrength(%q) valid = %v, want %v", tt.password, valid, tt.valid)
		}
		if message != tt.message {
			t.Errorf("ValidatePasswordStrength(%q) message = %q, want %q", tt.password, message, tt.message)
		}
	}
}

func TestSanitizeString(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"  hello  ", "hello"},
		{"hello\x00world", "helloworld"},
		{"  test\x00string  ", "teststring"},
		{"normal text", "normal text"},
	}

	for _, tt := range tests {
		result := SanitizeString(tt.input)
		if result != tt.expected {
			t.Errorf("SanitizeString(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestValidationErrors_Error(t *testing.T) {
	ve := &ValidationErrors{
		Error: "Validation failed",
		Details: []ValidationError{
			{Field: "title", Message: "Title is required"},
			{Field: "author", Message: "Author must be a valid email"},
		},
	}

	errMsg := ve.Error()
	if errMsg == "" {
		t.Fatal("Expected non-empty error message")
	}

	if !contains(errMsg, "title") || !contains(errMsg, "author") {
		t.Errorf("Expected error message to contain field names, got: %s", errMsg)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && indexOf(s, substr) >= 0))
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
