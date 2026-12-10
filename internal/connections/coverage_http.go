package connections

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/plaidprofile"
	"io"
	"net/http"
	"time"
)

// CoveragePage reads only an initialized Item's selected account and date window; it never changes history scope.
func (p *HTTPProvider) CoveragePage(parent context.Context, token Secret, account, first, last string, offset int) ([]byte, error) {
	if p == nil || p.coverage == nil || !p.config.ConsentExpiresAt.After(time.Now()) || !secretValid(token) || !opaqueRE.MatchString(account) || (offset != 0 && offset != 500) {
		return nil, failed("invalid_request")
	}
	if !validCoverageDates(CoverageRequest{StartDate: first, EndDate: last}) {
		return nil, failed("invalid_request")
	}
	body, _ := json.Marshal(map[string]any{"client_id": p.config.ClientID.value, "secret": p.config.ClientSecret.value, "access_token": token.value, "start_date": first, "end_date": last, "options": map[string]any{"account_ids": []string{account}, "count": 500, "offset": offset, "include_original_description": true}})
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	defer cancel()
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, p.profile.BaseURL()+"/transactions/get", bytes.NewReader(body))
	if e != nil || !p.profile.AllowsCoverage(req) {
		return nil, failed("invalid_request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Plaid-Version", plaidprofile.APIVersion)
	resp, e := p.coverage.Do(req)
	if e != nil {
		return nil, failed("provider_unavailable")
	}
	defer resp.Body.Close()
	raw, e := io.ReadAll(io.LimitReader(resp.Body, (2<<20)+1))
	if e != nil || ctx.Err() != nil || resp.StatusCode != 200 {
		return nil, failed("provider_unavailable")
	}
	if len(raw) > 2<<20 {
		return nil, failed("coverage_limit")
	}
	return raw, nil
}
