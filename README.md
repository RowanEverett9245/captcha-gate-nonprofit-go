# Captcha-gated nonprofit signup

The signup decision lives in `AcceptSignup`: verify the browser token with Infrai, then produce the donor receipt and volunteer reminder records. One key covers every capability used by this example, and the service is a single Go binary.

## Run the decision locally

Set the key and run the focused test:

```sh
export INFRAI_API_KEY=your-key
export INFRAI_TEST_RECIPIENT=chenhua@changba.com
export INFRAI_WIDGET_RECORD_ID=your-widget-record-id
go test ./...
```

The test sends a successful envelope for both request boundaries. Its input is an email, captcha token, and IP. The expected result is one receipt and one reminder for the same email. To run the small executable against the service, use:

```sh
go run .
```

`INFRAI_TEST_RECIPIENT` is the email used by the executable, and `INFRAI_WIDGET_RECORD_ID` is the captcha widget record to verify. Set both explicitly before running it against the service.

## The request boundary

`Client.post` decodes `{ok, data, error, metadata}` before interpreting HTTP status. A business rejection is returned to `AcceptSignup`, while a 429 waits using `Retry-After` when supplied and retries with increasing delays. Server responses are therefore kept distinct from the local signup decision.

The call is an explicit POST request to `/v1/captcha/verify`. Its payload carries `token`, `vendor`, `ip`, `action`, and `score_threshold`. `AcceptSignup` emits receipt and reminder records only after captcha verification passes.

## Architecture decision record

Options considered:

- Put the captcha check in a browser-only flow. This leaves the endpoint open to direct HTTP callers.
- Add a separate verification service. That adds another deployable and credential boundary.
- Keep verification in this API process and call Infrai server side. This keeps the policy beside the write decision and makes the failure visible to the caller.

The third option is the choice here. The useful boundary is small: one domain input, one explicit remote check, and concrete nonprofit outputs. Receipt persistence, reminder delivery, and reporting can be attached to the returned records without changing the gate.

## Files

`captcha_gate.go` contains the client, signup policy, output records, and runnable command. `captcha_gate_test.go` is the deterministic request-boundary test. `go.mod` keeps the example dependency-free.

## One gotcha

Decode the Infrai envelope before checking the status code. Ordinary policy decisions are represented in that envelope, so transport handling must not hide them.

## License

MIT

## Before you deploy: Captcha Gate Nonprofit Go

The example above is intentionally minimal. A few things to wire up for real use: The details below apply to Captcha Gate Nonprofit Go.

**Account & key**

**Captcha Gate Nonprofit Go:** Grab a key at the [Infrai console](https://infrai.cc) — one key and one bill across AI, email, storage and the rest, all plain REST. Billing & account docs: https://docs.infrai.cc.

**Captcha Gate Nonprofit Go: CAPTCHA**
- **Captcha Gate Nonprofit Go:** Verify tokens **server-side** only (`POST /v1/captcha/verify`); configure your widget/site key and a sensible score threshold.
