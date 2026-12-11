package transfer

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/justin-napolitano/jayburd-bookkeeping/internal/ledger"
)

var topicPattern = regexp.MustCompile(`^projects/[a-z][a-z0-9-]{4,62}/topics/[A-Za-z][A-Za-z0-9._~-]{2,254}$`)

// AccessTokens supplies workload metadata access tokens without credential discovery.
type AccessTokens interface {
	AccessToken(context.Context) (string, error)
}

// Publisher relays committed metadata-only outbox heads through a fixed Pub/Sub topic.
type Publisher struct {
	service        *Service
	binding, topic string
	tokens         AccessTokens
	client         *http.Client
}

// ValidTopic rejects selectors that could escape the fixed Google Pub/Sub endpoint.
func ValidTopic(topic string) bool { return topicPattern.MatchString(topic) }

// NewPublisher performs no I/O; an explicit topic opt-in is required by composition.
func NewPublisher(db ledger.Beginner, binding, topic string, tokens AccessTokens, transport http.RoundTripper) (*Publisher, error) {
	if db == nil || !uuid.MatchString(binding) || !ValidTopic(topic) || tokens == nil || transport == nil {
		return nil, errors.New("transfer_configuration_rejected")
	}
	return &Publisher{&Service{DB: db}, binding, topic, tokens, &http.Client{Transport: transport, Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

// Tick publishes outside SQL transactions and acknowledges only confirmed publication.
func (p *Publisher) Tick(parent context.Context) error {
	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	defer cancel()
	raw, err := p.service.call(ctx, "SELECT banking.transfer_notifications($1)", p.binding)
	if err != nil {
		return err
	}
	var events []struct {
		Entity  string `json:"entity_id"`
		Book    string `json:"book_id"`
		Source  string `json:"source_account_id"`
		Through string `json:"through"`
		Time    string `json:"recorded_at"`
	}
	if json.Unmarshal(raw, &events) != nil || events == nil || len(events) > 25 {
		return failure(nil)
	}
	for _, event := range events {
		if !uuid.MatchString(event.Entity) || !uuid.MatchString(event.Book) || !uuid.MatchString(event.Source) || !regexp.MustCompile(`^[1-9][0-9]{0,18}$`).MatchString(event.Through) {
			return failure(nil)
		}
		if _, err = time.Parse(time.RFC3339Nano, event.Time); err != nil {
			return failure(nil)
		}
		id := sha256.Sum256([]byte(event.Entity + ":" + event.Book + ":" + event.Source + ":" + event.Through))
		data := map[string]string{"profile": "analytics-transfer-wakeup-v1", "entity_id": event.Entity, "book_id": event.Book, "source_account_id": event.Source, "through": event.Through}
		envelope, _ := json.Marshal(map[string]any{"specversion": "1.0", "id": hex.EncodeToString(id[:]), "source": "urn:jayburd:source-transfer:" + event.Entity + ":" + event.Book,
			"type": "org.jnap.jayburd.source.changed.v1", "time": event.Time, "datacontenttype": "application/json", "dataschema": "urn:jnap:schema:jayburd.source.changed:1", "data": data})
		if err = p.publish(ctx, envelope); err != nil {
			return err
		}
		// Acknowledgement may be retried; source ordering and stable event identity make it harmless.
		if _, err = p.service.call(ctx, "SELECT jsonb_build_object('acknowledged',true) FROM banking.ack_transfer_notification($1,$2,$3)", p.binding, event.Source, event.Through); err != nil {
			return err
		}
	}
	return nil
}

// publish accepts only an affirmative Pub/Sub receipt, never a redirect or transport timeout.
func (p *Publisher) publish(ctx context.Context, envelope []byte) error {
	token, err := p.tokens.AccessToken(ctx)
	if err != nil || token == "" || strings.ContainsAny(token, " \r\n\t") {
		return failure(nil)
	}
	body, _ := json.Marshal(map[string]any{"messages": []any{map[string]any{"data": base64.StdEncoding.EncodeToString(envelope), "attributes": map[string]string{"content-type": "application/cloudevents+json"}}}})
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://pubsub.googleapis.com/v1/"+p.topic+":publish", bytes.NewReader(body))
	if err != nil {
		return failure(nil)
	}
	r.Header.Set("Authorization", "Bearer "+token)
	r.Header.Set("Content-Type", "application/json")
	response, err := p.client.Do(r)
	if err != nil {
		return failure(nil)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return failure(nil)
	}
	raw, err := io.ReadAll(io.LimitReader(response.Body, 65537))
	var receipt struct {
		IDs []string `json:"messageIds"`
	}
	if err != nil || len(raw) > 65536 || json.Unmarshal(raw, &receipt) != nil || len(receipt.IDs) != 1 || receipt.IDs[0] == "" {
		return failure(nil)
	}
	return nil
}
