```
  ███████  █████  ██████  ██      ██ ██   ██
  ██      ██   ██ ██   ██ ██      ██ ██  ██
  ███████ ███████ ██████  ██      ██ █████
       ██ ██   ██ ██      ██      ██ ██  ██
  ███████ ██   ██ ██      ███████ ██ ██   ██
═══════════════════════════════════════════════
  SAPLIY INTEGRATIONS · CONNECTOR LAYER
  Stripe · PayPal · Square · Twilio · SendGrid
  Slack · PagerDuty · DataDog
═══════════════════════════════════════════════
```

**Sapliy is an AI-native Financial Operations Intelligence Layer that turns business goals into reliable, explainable, auditable financial outcomes — by orchestrating the systems companies already run (Stripe, PayPal, Paddle, HubSpot, Xero), not replacing them.**

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go](https://img.shields.io/badge/Go-1.21-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Build](https://img.shields.io/badge/build-passing-brightgreen.svg)](https://github.com/Sapliy/sapliy-integrations)

---

## What is this?

This repository is the **connector layer** of the Sapliy platform: pre-built Go connectors for the payment gateways, notification services, and monitoring platforms Sapliy orchestrates. Each connector verifies provider webhook signatures, exposes typed events, and normalizes provider payloads into the Sapliy event model — so the Operational Playbooks (Revenue Recovery & Dunning, Refund Approval Orchestration, Invoice Reminders) can act on events from any connected system without knowing the provider's quirks.

Each connector:

- ✅ Verifies webhook signatures (HMAC/timestamp tolerance) — Stripe, PayPal, Square, Slack
- ✅ Provides typed event structs and payloads
- ✅ Converts events to the Sapliy event format (`ToSapliyEvent()`)
- ✅ Ships structured logging
- ⏳ Retry with exponential backoff (in progress)
- ⏳ Unit tests (in progress — none exist yet)

---

## Key features

- 💳 **Payment connectors** — Stripe, PayPal, Square with payment, order, subscription, and webhook support.
- 📨 **Notification connectors** — Twilio (SMS), SendGrid (email with templates), Slack (alerts + interactive approval requests).
- 📈 **Monitoring connectors** — PagerDuty (incident management) and DataDog (logs and metrics).
- 🔐 **Webhook security** — timestamp-tolerance HMAC verification (Stripe `v1` scheme, Slack `v0` scheme, Square/PayPal signatures).
- 🔀 **Provider normalization** — maps provider events onto the unified financial event model consumed by the Playbook Engine (`payment.failed`, `refund.requested`, `invoice.overdue`).
- 👤 **Human-in-the-loop** — the Slack connector can send Approve/Reject button messages for refund approvals over the policy threshold.

---

## Quickstart

### Stripe webhook handler

```go
import "github.com/sapliy/sapliy-integrations/connectors/stripe"

conn := stripe.NewConnector(stripe.Config{
    APIKey:        os.Getenv("STRIPE_API_KEY"),
    WebhookSecret: os.Getenv("STRIPE_WEBHOOK_SECRET"),
})

func handleStripeWebhook(w http.ResponseWriter, r *http.Request) {
    event, err := conn.ParseWebhook(r) // verifies the Stripe-Signature header
    if err != nil {
        http.Error(w, "Invalid webhook", http.StatusBadRequest)
        return
    }

    // Emit onto the Sapliy event bus as a normalized financial event
    // (e.g. invoice.payment_failed -> payment.failed, consumed by the
    // Revenue Recovery & Dunning playbook)
    sapliy.Emit(event.Type, event.ToSapliyEvent())
}
```

### Slack approval requests (refund playbook)

The Slack connector's `SendApprovalRequest` posts an interactive Approve/Reject message — exactly what the **Refund Approval Orchestration** playbook uses to surface `>$1,000` decisions for manager approval:

```go
import "github.com/sapliy/sapliy-integrations/connectors/slack"

conn := slack.NewConnector(slack.Config{
    BotToken: os.Getenv("SLACK_BOT_TOKEN"),
})

_, err := conn.SendApprovalRequest(
    ctx,
    "#finance",
    "Refund approval",
    "Refund of $1,200.00 for cust_123",
    "appr_123",
)
```

### PayPal

```go
import "github.com/sapliy/sapliy-integrations/connectors/paypal"

conn := paypal.NewConnector(paypal.Config{
    ClientID: os.Getenv("PAYPAL_CLIENT_ID"),
    Secret:   os.Getenv("PAYPAL_SECRET"),
    WebhookID: os.Getenv("PAYPAL_WEBHOOK_ID"),
    // BaseURL defaults to the PayPal sandbox
})

token, err := conn.GetAccessToken(ctx) // cached + auto-refreshed OAuth2 token
```

### Square

```go
import "github.com/sapliy/sapliy-integrations/connectors/square"

conn := square.NewConnector(square.Config{
    AccessToken:   os.Getenv("SQUARE_ACCESS_TOKEN"),
    Environment:   "sandbox", // or "production"
    WebhookSecret: os.Getenv("SQUARE_WEBHOOK_SECRET"),
})
```

---

## Architecture / How it works

Every connector follows the same shape — `Config` → `NewConnector` → typed methods + webhook verification + `ToSapliyEvent()` — so the Playbook Engine consumes a single, provider-agnostic event format.

```mermaid
flowchart LR
    subgraph Providers["Provider systems"]
        Pay["Stripe · PayPal · Square"]
        Notif["Twilio · SendGrid · Slack"]
        Ops["PagerDuty · DataDog"]
    end

    Pay -->|"webhooks"| C["Connector layer<br/>HMAC verification · typed events"]
    Notif -->|"REST APIs"| C
    Ops -->|"REST APIs"| C

    C -->|"ToSapliyEvent() normalized payload"| Bus["Sapliy Event Bus"]
    Bus --> PB["Playbook Engine (sapliy-ecosystem)"]
    PB --> ADL[("Audit Decision Log")]
    Bus -->|"payment.failed · refund.requested · invoice.overdue"| PB
```

**Event mapping to the MVP playbooks**

| Provider event | Sapliy financial event | Playbook |
|----------------|------------------------|----------|
| Stripe `invoice.payment_failed` | `payment.failed` | Revenue Recovery & Dunning |
| PayPal `PAYMENT.SALE.DENIED` | `payment.failed` | Revenue Recovery & Dunning |
| Refund request (`refund.requested`) | `refund.requested` | Refund Approval Orchestration |
| Overdue invoice (`invoice.overdue`) | `invoice.overdue` | Invoice Reminders |

> **Status:** the backend normalizes Stripe and PayPal events today. Connector-level event-mapping helpers (e.g. `invoice.payment_failed`) and their tests are planned.

---

## Project structure

```
connectors/
├── stripe/       # payment intents, refunds, webhooks (HMAC verification)
├── paypal/       # orders, subscriptions, webhooks (OAuth2 token caching)
├── square/       # payments, customers, webhooks (sandbox/production environments)
├── twilio/       # SMS delivery
├── sendgrid/     # transactional email
├── slack/        # messaging, alerts, interactive approval requests, signature verification
├── pagerduty/    # incident events + webhooks
└── datadog/      # metrics and logs
```

Each connector package is self-contained: import it by its subpath and construct with `NewConnector(config)`.

---

## Operational Playbooks

The connectors feed the three MVP playbooks by making provider events available in a uniform shape:

- **Revenue Recovery & Dunning** — Stripe `invoice.payment_failed` and PayPal `PAYMENT.SALE.DENIED` become `payment.failed`, the event that starts the dunning retry schedule.
- **Refund Approval Orchestration** — refund requests route to the policy engine; Slack `SendApprovalRequest` surfaces over-threshold approvals to finance.
- **Invoice Reminders** — overdue-invoice signals from connected billing systems trigger the reminder cadence.

---

## Development

```bash
go build ./...        # compile all connectors
go vet ./...          # static checks
go test ./...         # run tests (currently none; contributions welcome)
```

- **Stack** — Go 1.21+, standard library HTTP, HMAC/SHA-256 for signature verification, `github.com/google/uuid`.
- **Conventions** — one package per connector under `connectors/`; keep connectors stdlib-light so they stay embeddable in any Go service.
- **Roadmap** — event-mapping helpers for dunning/refund scenarios, unit tests for every connector, and exponential backoff retry.

---

## License

MIT. See [LICENSE](LICENSE).

## Links

- Docs — Sapliy documentation site (`/integrations`, `/concepts/architecture`)
- GitHub — [github.com/Sapliy](https://github.com/Sapliy)
- Related repos — [sapliy-ecosystem](https://github.com/Sapliy/sapliy-ecosystem) (backend + Playbook Engine) · [sapliy-sdk-go](https://github.com/Sapliy/sapliy-sdk-go) · [sapliy-sdk-node](https://github.com/Sapliy/sapliy-sdk-node) · [sapliy-sdk-python](https://github.com/Sapliy/sapliy-sdk-python) · [sapliy-cli](https://github.com/Sapliy/sapliy-cli) · [sapliy-automation](https://github.com/Sapliy/sapliy-automation) (console)