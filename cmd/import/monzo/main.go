package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/alecthomas/kong"
)

var cli struct {
	Start string `help:"Start date (YYYY-MM-DD)." short:"s" required:""`
	End   string `help:"End date (YYYY-MM-DD)." short:"e" required:""`

	AccessToken string `help:"Monzo API access token." env:"MONZO_ACCESS_TOKEN" required:""`
	UserId      string `help:"Monzo user ID." env:"MONZO_USER_ID" required:""`
	AccountId   string `help:"Monzo account ID." env:"MONZO_ACCOUNT_ID" required:""`
}

type MonzoClient struct {
	url         string
	accessToken string
}

func NewMonzoClient(accessToken string) MonzoClient {
	return MonzoClient{url: "https://api.monzo.com", accessToken: accessToken}
}

func (mz *MonzoClient) buildRequest(path string, body io.Reader) *http.Request {
	req, err := http.NewRequest(http.MethodGet, mz.url+path, body)
	if err != nil {
		panic(err)
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", cli.AccessToken))

	return req
}

func (mz *MonzoClient) doRequest(req *http.Request) (*[]byte, error) {
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return &body, nil
}

func (mz *MonzoClient) WhoAmI() (*[]byte, error) {
	req := mz.buildRequest("/ping/whoami", nil)
	resp, err := mz.doRequest(req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (mz *MonzoClient) Transactions(accountId, since, before string) (*TransactionApiResponse, error) {
	req := mz.buildRequest("/transactions", nil)
	q := req.URL.Query()
	q.Set("account_id", accountId)
	q.Set("since", since)
	q.Set("before", before)
	req.URL.RawQuery = q.Encode()

	resp, err := mz.doRequest(req)
	if err != nil {
		return nil, err
	}

	var result TransactionApiResponse
	err = json.Unmarshal(*resp, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

type TransactionApiResponse struct {
	Transactions []MonzoTransaction `json:"transactions"`
}

type MonzoTransaction struct {
	ID                                   string `json:"id"`
	Created                              string `json:"created"`
	Description                          string `json:"description"`
	Amount                               int    `json:"amount"`
	Currency                             string `json:"currency"`
	Notes                                string `json:"notes"`
	Category                             string `json:"category"`
	IsLoad                               bool   `json:"is_load"`
	Settled                              string `json:"settled"`
	LocalAmount                          int    `json:"local_amount"`
	LocalCurrency                        string `json:"local_currency"`
	Updated                              string `json:"updated"`
	AccountID                            string `json:"account_id"`
	UserID                               string `json:"user_id"`
	Scheme                               string `json:"scheme"`
	DedupeID                             string `json:"dedupe_id"`
	Originator                           bool   `json:"originator"`
	IncludeInSpending                    bool   `json:"include_in_spending"`
	CanBeExcludedFromBreakdown           bool   `json:"can_be_excluded_from_breakdown"`
	CanBeMadeSubscription                bool   `json:"can_be_made_subscription"`
	CanSplitTheBill                      bool   `json:"can_split_the_bill"`
	CanAddToTab                          bool   `json:"can_add_to_tab"`
	CanMatchTransactionsInCategorization bool   `json:"can_match_transactions_in_categorization"`
	AmountIsPending                      bool   `json:"amount_is_pending"`
}

func main() {
	kong.Parse(&cli)
	fmt.Printf("Importing Monzo data from %s to %s.\n", cli.Start, cli.End)

	client := NewMonzoClient(cli.AccessToken)
	transactionResponse, err := client.Transactions(cli.AccountId, cli.Start, cli.End)
	if err != nil {
		panic(err)
	}

	fmt.Printf("%+v", transactionResponse.Transactions[0])
}
