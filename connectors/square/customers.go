package square

import (
	"context"
	"encoding/json"
	"fmt"
)

// CreateCustomerRequest represents payload to create a customer.
type CreateCustomerRequest struct {
	IdempotencyKey string `json:"idempotency_key,omitempty"`
	GivenName      string `json:"given_name,omitempty"`
	FamilyName     string `json:"family_name,omitempty"`
	EmailAddress   string `json:"email_address,omitempty"`
	PhoneNumber    string `json:"phone_number,omitempty"`
	ReferenceID    string `json:"reference_id,omitempty"`
	Note           string `json:"note,omitempty"`
}

// CustomerResponse represents a customer object wrapper.
type CustomerResponse struct {
	Customer Customer `json:"customer"`
}

// Customer represents a Square customer profile.
type Customer struct {
	ID             string `json:"id"`
	CreationSource string `json:"creation_source"`
	GivenName      string `json:"given_name"`
	FamilyName     string `json:"family_name"`
	EmailAddress   string `json:"email_address"`
}

// CreateCustomer creates a new customer profile.
func (c *Connector) CreateCustomer(ctx context.Context, req CreateCustomerRequest) (*CustomerResponse, error) {
	resp, err := c.doRequest(ctx, "POST", "/v2/customers", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("create customer failed: %d", resp.StatusCode)
	}

	var result CustomerResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// SearchCustomersRequest represents payload to search customers.
type SearchCustomersRequest struct {
	Query CustomerQuery `json:"query"`
}

type CustomerQuery struct {
	Filter CustomerFilter `json:"filter"`
}

type CustomerFilter struct {
	EmailAddress *ExactMatch `json:"email_address,omitempty"`
}

type ExactMatch struct {
	Exact string `json:"exact"`
}

// SearchCustomers searches for customers (e.g., by email).
func (c *Connector) SearchCustomers(ctx context.Context, email string) ([]Customer, error) {
	req := SearchCustomersRequest{
		Query: CustomerQuery{
			Filter: CustomerFilter{
				EmailAddress: &ExactMatch{Exact: email},
			},
		},
	}

	resp, err := c.doRequest(ctx, "POST", "/v2/customers/search", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("search customers failed: %d", resp.StatusCode)
	}

	var result struct {
		Customers []Customer `json:"customers"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Customers, nil
}
