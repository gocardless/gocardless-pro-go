package gocardless

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// BankDetailsLookupService manages bank_details_lookups
type BankDetailsLookupServiceImpl struct {
	config Config
}

// BankDetailsLookup model
type BankDetailsLookup struct {
	AvailableDebitSchemes       []string `url:"available_debit_schemes,omitempty" json:"available_debit_schemes,omitempty"`
	BankName                    string   `url:"bank_name,omitempty" json:"bank_name,omitempty"`
	Bic                         string   `url:"bic,omitempty" json:"bic,omitempty"`
	PayerNameVerificationResult string   `url:"payer_name_verification_result,omitempty" json:"payer_name_verification_result,omitempty"`
}

type BankDetailsLookupService interface {
	Create(ctx context.Context, p BankDetailsLookupCreateParams, opts ...RequestOption) (*BankDetailsLookup, error)
}

// BankDetailsLookupCreateParams parameters
type BankDetailsLookupCreateParams struct {
	AccountHolderName string `url:"account_holder_name,omitempty" json:"account_holder_name,omitempty"`
	AccountNumber     string `url:"account_number,omitempty" json:"account_number,omitempty"`
	BankCode          string `url:"bank_code,omitempty" json:"bank_code,omitempty"`
	BranchCode        string `url:"branch_code,omitempty" json:"branch_code,omitempty"`
	CountryCode       string `url:"country_code,omitempty" json:"country_code,omitempty"`
	Iban              string `url:"iban,omitempty" json:"iban,omitempty"`
}

// Create
// Performs a bank details lookup. As part of the lookup, a modulus check and
// reachability check are performed.
//
// For UK (Bacs) and Eurozone (SEPA) bank accounts, where an account holder name
// is provided
// (and an account number, a sort code or an IBAN are already present), we run
// Payer Name Verification
// to check that the account holder name matches the bank account details held
// by the relevant bank.
// If there is no match, the endpoint will return a 422 - validation error on
// account_holder_name:
// "Account holder name does not match bank account details provided".
//
// Otherwise, the result is returned in `payer_name_verification_result`:
//
// - `full`: the name matches the name held by the bank.
// - `close`: the name is a close but not exact match. Whether a name counts as
// close is decided by the payer's bank, so it can vary from bank to bank.
// - `cannot_perform_verification`: the check was attempted but could not be
// completed, for example because the bank does not support it or did not
// respond in time.
// - `null`: no check was performed, because the scheme does not support Payer
// Name Verification or no account holder name was provided.
//
// Sandbox: Payer Name Verification is simulated in sandbox rather than run
// against the bank. To trigger each result, use the test bank details from the
// testing instructions
// (https://docs.gocardless.com/docs/developer-resources/scenario-simulators#payer-name-verification)
// and set `account_holder_name` to `full match`, `close match`, `no match` or
// `cannot perform verification` (not case sensitive). With any other name, no
// check is performed.
//
// If your request returns an error
// (https://docs.gocardless.com/docs/api-reference/responses-and-errors) or the
// `available_debit_schemes`
// attribute is an empty array, you will not be able to collect payments from
// the
// specified bank account. GoCardless may be able to collect payments from an
// account
// even if no `bic` is returned.
//
// Bank account details may be supplied using local details
// (https://docs.gocardless.com/docs/api-reference/local-bank-details) or an
// IBAN.
//
// ACH scheme For compliance reasons, an extra validation step is done using
// a third-party provider to make sure the customer's bank account can accept
// Direct Debit. If a bank account is discovered to be closed or invalid, the
// customer is requested to adjust the account number/routing number and
// succeed in this check to continue with the flow.
//
// Note: Usage of this endpoint is monitored. If your organisation relies on
// GoCardless for
// modulus or reachability checking but not for payment collection, please get
// in touch.
func (s *BankDetailsLookupServiceImpl) Create(ctx context.Context, p BankDetailsLookupCreateParams, opts ...RequestOption) (*BankDetailsLookup, error) {

	uri, err := url.Parse(fmt.Sprintf("%s/bank_details_lookups", s.config.Endpoint()))
	if err != nil {
		return nil, err
	}

	o := &requestOptions{
		retries: 3,
	}
	for _, opt := range opts {
		err := opt(o)
		if err != nil {
			return nil, err
		}
	}
	if o.idempotencyKey == "" {
		o.idempotencyKey = NewIdempotencyKey()
	}

	var body io.Reader

	var buf bytes.Buffer
	err = json.NewEncoder(&buf).Encode(map[string]interface{}{
		"bank_details_lookups": p,
	})
	if err != nil {
		return nil, err
	}
	body = &buf

	req, err := http.NewRequest("POST", uri.String(), body)
	if err != nil {
		return nil, err
	}
	req = req.WithContext(ctx)
	req.Header.Set("Authorization", "Bearer "+s.config.Token())
	req.Header.Set("GoCardless-Version", "2015-07-06")
	req.Header.Set("GoCardless-Client-Library", "gocardless-pro-go")
	req.Header.Set("GoCardless-Client-Version", ClientLibVersion)
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", o.idempotencyKey)

	for key, value := range o.headers {
		req.Header.Set(key, value)
	}

	client := s.config.Client()
	if client == nil {
		client = defaultClient
	}

	var result struct {
		Err               *APIError          `json:"error"`
		BankDetailsLookup *BankDetailsLookup `json:"bank_details_lookups"`
	}

	err = try(o.retries, func() error {
		res, err := client.Do(req)
		if err != nil {
			return err
		}
		defer res.Body.Close()

		err = responseErr(res)
		if err != nil {
			return err
		}

		err = json.NewDecoder(res.Body).Decode(&result)
		if err != nil {
			return err
		}

		if result.Err != nil {
			return result.Err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	if result.BankDetailsLookup == nil {
		return nil, errors.New("missing result")
	}

	return result.BankDetailsLookup, nil
}
