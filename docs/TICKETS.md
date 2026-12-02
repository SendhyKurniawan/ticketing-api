# Ticket backlog

Work it like a real team: open each ticket as a GitHub/Gitea **Issue**, work on a branch named `tck-XXX-short-name`, then open a **Pull Request** that references the issue (`Closes #12`). Every PR that changes logic must include tests.

Tickets marked ⭐ are the priority ones.

---

## Month 1: setup and small bugs

- [ ] ⭐ **TCK-101 Run the service locally.** Follow the README until `GET /healthz` returns `ok`. If a step is missing or wrong, fix the README.
- [ ] **TCK-102 Code standards.** Add `.golangci.yml` (golangci-lint v2) and run it in CI. Fix every warning it reports.
- [ ] **TCK-103 Bug: reporter is not checked.** `POST /tickets` with a `reporter_id` that does not exist still succeeds. It should be rejected with 422. Add `UserRepository.Exists` and its tests.

## Month 2: small tasks, code and docs

- [ ] **TCK-201 Config validation.** `APP_ENV` may only be `dev`, `staging` or `production`, and `PORT` must be a number. The app must stop with a clear message when the config is wrong. Add tests for `config.Load`.
- [ ] **TCK-202 Repository docs.** Add `CONTRIBUTING.md` (branch naming, commit format, review process) and `.github/pull_request_template.md`.
- [ ] **TCK-203 Refactor: ID parsing helper.** Move `:id` parsing into one function used by every handler.

## Month 3: medium tasks, error handling, layering, unit tests

- [ ] ⭐ **TCK-301 Per-field validation errors.** Replace the raw validator message with:
  `{"error":{"code":"validation_error","message":"...","fields":{"title":"min 5 characters"}}}`
- [ ] **TCK-302 JSON recovery.** Replace `gin.Recovery()` with middleware that logs the panic with its stack trace and `request_id`, then returns a 500 in the standard error format.
- [ ] **TCK-303 Don't leak database errors.** Map unique violations to 409 and every other error to a generic 500. Add a test proving Postgres error messages never reach the client.
- [ ] **TCK-304 Create handler tests.** `httptest` tests for a valid body, a non-JSON body, and missing fields.

## Month 4: intermediate tasks, business logic, pagination, validation

- [ ] ⭐ **TCK-401 Ticket list with pagination.** Endpoint `GET /tickets?page=1&per_page=20&status=open&priority=high`. `per_page` is capped at 100. The response includes `meta: {page, per_page, total}`.
- [ ] ⭐ **TCK-402 Status workflow.** Allowed transitions: `open → in_progress → resolved → closed` and `resolved → in_progress` (reopen). Any other transition is rejected with 422. Write a table-driven test covering every combination.
- [ ] **TCK-403 Assign a ticket.** Only users with the `agent` role can be assignees. Assigning automatically moves status `open` to `in_progress`.

## Month 5: documentation and security

- [ ] ⭐ **TCK-501 Register and login.** Passwords are hashed with bcrypt. Login returns an HS256 JWT. Add `JWT_SECRET` (at least 32 characters, required) and `ACCESS_TOKEN_TTL` to the config.
- [ ] ⭐ **TCK-502 Auth middleware.** Every `/tickets` route requires a token. `reporter_id` comes from the token claims, not the body (remove the TODO in `service/ticket_service.go`).
- [ ] ⭐ **TCK-503 Access control (prevent IDOR).** Reporters see only their own tickets. Agents see tickets assigned to them. Admins see everything. Only admins may `DELETE`. Add tests for every role.
- [ ] **TCK-504 Sensitive data protection.** Rate limit `/auth/login`, mask emails in logs (`s***@mail.com`), and add a test proving `password_hash` never appears in a response.
- [ ] ⭐ **TCK-505 OpenAPI docs.** Run `swag init`, serve Swagger UI at `/docs`, and annotate every endpoint including its error schema.

## Month 6: large tasks, release, handover

- [ ] **TCK-601 Versioned database migrations.** Replace `AutoMigrate` with `golang-migrate` (`migrations/0001_init.up.sql` / `.down.sql`) and add a `comments` table.
- [ ] **TCK-602 Ticket comments.** `POST` and `GET /tickets/{id}/comments` with the same access rules as TCK-503.
- [ ] ⭐ **TCK-603 Release flow.** CI builds the image. Merging to `main` deploys to staging, a `v*` tag deploys to production. Update `CHANGELOG.md` and tag `v1.0.0`.
- [ ] **TCK-604 Handover.** Write `HANDOVER.md` covering how to run it, the env var list, the deploy flow, known issues and recommendations. Prepare a 10-minute presentation.
