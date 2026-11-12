#!/usr/bin/env python3
"""Generate Phase 0 OpenAPI 3.1 skeleton specs for Ruqqi Academy rebuild.
Source of truth: docs/REBUILD-BACKEND-PLAN.md §4/§7, docs/REBUILD-DATABASE-SCHEMA.md.
Output: docs/api/{identity,catalogue,learning,commerce,content,platform}.yaml
Self-contained files; no cross-file $refs.
"""
import os, yaml

OUT = os.path.expanduser("~/workspace/projects/go-course-platform/docs/api")
DESC = ("Phase 0 skeleton \u2014 endpoints per REBUILD-BACKEND-PLAN.md \u00a74; "
        "implementations land in Phases 1\u20135.")

ERROR_CODES = ["UNAUTHENTICATED", "FORBIDDEN", "NOT_FOUND", "VALIDATION_FAILED",
               "CONFLICT", "RATE_LIMITED", "INTERNAL"]

def common_components(domain_schemas):
    return {
        "securitySchemes": {
            "BearerAuth": {
                "type": "http",
                "scheme": "bearer",
                "bearerFormat": "JWT",
                "description": ("Access JWT (15 min) issued by the identity service. "
                                "Browser flows carry it in an httpOnly cookie set by identity; "
                                "API clients send it as `Authorization: Bearer <token>`."),
            }
        },
        "schemas": {
            "Error": {
                "type": "object",
                "required": ["error"],
                "properties": {
                    "error": {
                        "type": "object",
                        "required": ["code", "message"],
                        "properties": {
                            "code": {"type": "string", "enum": ERROR_CODES},
                            "message": {"type": "string"},
                            "details": {
                                "type": "array",
                                "items": {
                                    "type": "object",
                                    "properties": {
                                        "field": {"type": "string"},
                                        "message": {"type": "string"},
                                    },
                                },
                            },
                        },
                    }
                },
            },
            **domain_schemas,
        },
        "parameters": {
            "CursorParam": {
                "name": "cursor", "in": "query", "required": False,
                "schema": {"type": "string"},
                "description": "Opaque pagination cursor returned as next_cursor by a previous page. Omit for the first page.",
            },
            "LimitParam": {
                "name": "limit", "in": "query", "required": False,
                "schema": {"type": "integer", "minimum": 1, "maximum": 100, "default": 20},
                "description": "Page size. Default 20, max 100.",
            },
        },
        "responses": {
            "BadRequest": {
                "description": "Validation failed.",
                "content": {"application/json": {"schema": {"$ref": "#/components/schemas/Error"}}},
            },
            "Unauthorized": {
                "description": "Missing, expired or invalid access token (code UNAUTHENTICATED).",
                "content": {"application/json": {"schema": {"$ref": "#/components/schemas/Error"}}},
            },
            "Forbidden": {
                "description": "Authenticated but not allowed (code FORBIDDEN).",
                "content": {"application/json": {"schema": {"$ref": "#/components/schemas/Error"}}},
            },
            "NotFound": {
                "description": "Resource not found (code NOT_FOUND).",
                "content": {"application/json": {"schema": {"$ref": "#/components/schemas/Error"}}},
            },
            "Conflict": {
                "description": "State conflict, e.g. duplicate resource (code CONFLICT).",
                "content": {"application/json": {"schema": {"$ref": "#/components/schemas/Error"}}},
            },
            "TooManyRequests": {
                "description": "Rate limit exceeded (code RATE_LIMITED). Retry after the Retry-After header value.",
                "headers": {"Retry-After": {"schema": {"type": "integer"}, "description": "Seconds to wait before retrying."}},
                "content": {"application/json": {"schema": {"$ref": "#/components/schemas/Error"}}},
            },
            "InternalError": {
                "description": "Unexpected server error (code INTERNAL). Response carries a request-id only; no stack trace is leaked.",
                "content": {"application/json": {"schema": {"$ref": "#/components/schemas/Error"}}},
            },
        },
    }

def data_envelope(ref, paged=False):
    if paged:
        return {"type": "object", "required": ["data"],
                "properties": {"data": {"type": "array", "items": {"$ref": ref}},
                               "next_cursor": {"type": ["string", "null"],
                                               "description": "Cursor for the next page; null when there is no further page."}}}
    return {"type": "object", "required": ["data"],
            "properties": {"data": {"$ref": ref}}}

def resp_ok(ref, desc="Success.", paged=False, status="200"):
    return {status: {"description": desc,
                     "content": {"application/json": {"schema": data_envelope(ref, paged)}}}}

def resp_err(*names):
    code_to_name = {"400": "BadRequest", "401": "Unauthorized", "403": "Forbidden",
                    "404": "NotFound", "409": "Conflict", "429": "TooManyRequests",
                    "500": "InternalError"}
    return {n: {"$ref": f"#/components/responses/{code_to_name[n]}"} for n in names}

def op(op_id, summary, tags, responses, security=None, parameters=None, request_body=None,
       description=None):
    o = {"operationId": op_id, "summary": summary, "tags": tags, "responses": responses}
    if description:
        o["description"] = description
    if security is not None:
        o["security"] = security
    if parameters:
        o["parameters"] = parameters
    if request_body:
        o["requestBody"] = request_body
    return o

AUTH = [{"BearerAuth": []}]
ADMIN_NOTE = "Requires ADMIN role or scoped grant (see REBUILD-BACKEND-PLAN.md §6)."
PAGED_PARAMS = [{"$ref": "#/components/parameters/CursorParam"},
                {"$ref": "#/components/parameters/LimitParam"}]
UUID = {"type": "string", "format": "uuid"}
TS = {"type": "string", "format": "date-time"}

def body(ref, required=True, desc=None):
    b = {"required": required,
         "content": {"application/json": {"schema": {"$ref": ref}}}}
    if desc:
        b["description"] = desc
    return b

def spec(service, title, port, paths, schemas):
    return {
        "openapi": "3.1.0",
        "info": {"title": title, "version": "0.1.0", "description": DESC},
        "servers": [
            {"url": "http://localhost:8080/api/v1", "description": "Gateway (local dev)"},
            {"url": f"http://localhost:{port}/api/v1",
             "description": f"{service} service (local dev, direct)"},
        ],
        "tags": [{"name": service}],
        "paths": paths,
        "components": common_components(schemas),
    }

def dump(name, s):
    with open(os.path.join(OUT, name), "w") as f:
        f.write("# Generated by scripts/gen_specs.py from REBUILD-BACKEND-PLAN.md §4/§7 and \"
                "REBUILD-DATABASE-SCHEMA.md. Phase 0 skeleton — do not hand-edit the shared "
                "components; regenerate instead.\n")
        yaml.safe_dump(s, f, sort_keys=False, allow_unicode=True, width=100)
    print("wrote", name, "paths:", len(s["paths"]))

# ---------------------------------------------------------------- identity
IDENTITY_SCHEMAS = {
    "User": {"type": "object", "required": ["id", "email", "role", "access", "created_at"],
             "properties": {
                 "id": UUID, "email": {"type": "string", "format": "email"},
                 "username": {"type": ["string", "null"]},
                 "name": {"type": ["string", "null"]},
                 "role": {"type": "string", "enum": ["USER", "ADMIN"]},
                 "access": {"type": "boolean",
                            "description": "Owner override: bypasses programme gating (identity-owned)."},
                 "email_verified_at": {"type": ["string", "null"], "format": "date-time"},
                 "image": {"type": ["string", "null"]},
                 "created_at": TS, "updated_at": TS}},
    "MeResponse": {"type": "object", "required": ["id", "email", "role", "enrolled_programme_slugs", "staff"],
                   "properties": {
                       "id": UUID, "email": {"type": "string", "format": "email"},
                       "username": {"type": ["string", "null"]},
                       "name": {"type": ["string", "null"]},
                       "role": {"type": "string", "enum": ["USER", "ADMIN"]},
                       "access": {"type": "boolean"},
                       "enrolled_programme_slugs": {"type": "array", "items": {"type": "string"},
                           "description": "Programme slugs from the access JWT enrolled[] claim, refreshed on enrolment."},
                       "staff": {"type": "boolean", "description": "True when the user holds any staff_permission grant."}}},
    "AuthTokens": {"type": "object", "required": ["access_token", "token_type", "expires_in"],
                   "properties": {
                       "access_token": {"type": "string", "description": "JWT, 15 min expiry. Carries sub, role, staff, enrolled[] and exp."},
                       "token_type": {"type": "string", "enum": ["Bearer"]},
                       "expires_in": {"type": "integer", "description": "Seconds until the access token expires (900).",
                                      "default": 900},
                       "refresh_token": {"type": "string",
                           "description": "TODO (Phase 1): confirm whether the refresh token is returned in the body for non-browser clients or cookie-only. Browser flows receive it as an httpOnly cookie; the raw token is never stored server-side (only its SHA-256 hash)."}}},
    "SignupRequest": {"type": "object", "required": ["email", "password"],
                      "properties": {
                          "email": {"type": "string", "format": "email"},
                          "username": {"type": "string"},
                          "name": {"type": "string"},
                          "password": {"type": "string", "minLength": 8,
                              "description": "TODO (Phase 1): exact password rules (minimum length, character classes) are not specified in the plan; bcrypt cost 12 is fixed."}}},
    "SigninRequest": {"type": "object", "required": ["identifier", "password"],
                      "properties": {
                          "identifier": {"type": "string", "description": "Email or username (CITEXT login)."},
                          "password": {"type": "string"}}},
    "VerifyEmailRequest": {"type": "object", "required": ["token"],
                           "properties": {"token": {"type": "string"}}},
    "ResendVerificationRequest": {"type": "object", "required": ["email"],
                                  "properties": {"email": {"type": "string", "format": "email"}}},
    "ForgotPasswordRequest": {"type": "object", "required": ["email"],
                              "properties": {"email": {"type": "string", "format": "email"}}},
    "ResetPasswordRequest": {"type": "object", "required": ["token", "password"],
                             "properties": {
                                 "token": {"type": "string", "description": "Single-use token, 1h expiry."},
                                 "password": {"type": "string", "minLength": 8}}},
    "ChangePasswordRequest": {"type": "object", "required": ["current_password", "new_password"],
                              "properties": {"current_password": {"type": "string"},
                                             "new_password": {"type": "string", "minLength": 8}}},
    "UpdateProfileRequest": {"type": "object",
                             "properties": {"name": {"type": "string"}}},
    "UpdateUserRequest": {"type": "object",
                          "properties": {
                              "role": {"type": "string", "enum": ["USER", "ADMIN"]},
                              "access": {"type": "boolean", "description": "Owner override flag."},
                              "name": {"type": "string"}}},
    "StaffPermission": {"type": "object",
                        "required": ["id", "user_id", "permission", "created_at"],
                        "properties": {
                            "id": UUID, "user_id": UUID,
                            "permission": {"type": "string", "enum": ["MANAGE_USERS", "MANAGE_COURSES", "MANAGE_PRICING", "MANAGE_SETTINGS", "DEV_BACKEND", "DEV_FRONTEND"]},
                            "programme_id": {"type": ["string", "null"], "format": "uuid",
                                "description": "Scope for MANAGE_COURSES. Null = all programmes (the only scope allowed to create programmes/modules)."},
                            "created_at": TS}},
    "SetPermissionsRequest": {"type": "object", "required": ["permissions"],
                              "properties": {"permissions": {"type": "array", "items": {"$ref": "#/components/schemas/StaffPermission"},
                                  "description": "Full replacement set of grants for the user (PUT semantics)."}}},
}

def id_paths():
    p = {}
    base = "/api/v1/identity"
    p[f"{base}/auth/signup"] = {"post": op(
        "signup", "Sign up with email/username + password", ["auth"],
        {**resp_ok("#/components/schemas/User", "User created (UNVERIFIED). Verification email sent.", status="201"),
         **resp_err("400", "409", "429", "500")},
        request_body=body("#/components/schemas/SignupRequest"),
        description="Creates the user UNVERIFIED and sends a verification email. Nothing needing a verified email (enrolment, checkout) works until verification. Rate limit: 5/min/IP (burst 10).")}
    p[f"{base}/auth/verify-email"] = {"post": op(
        "verifyEmail", "Verify email with token", ["auth"],
        {**resp_ok("#/components/schemas/User", "Email verified."),
         **resp_err("400", "404", "429", "500")},
        request_body=body("#/components/schemas/VerifyEmailRequest"))}
    p[f"{base}/auth/resend-verification"] = {"post": op(
        "resendVerification", "Resend verification email", ["auth"],
        {**resp_ok("#/components/schemas/User", "Verification email re-sent."),
         **resp_err("400", "404", "429", "500")},
        request_body=body("#/components/schemas/ResendVerificationRequest"))}
    p[f"{base}/auth/signin"] = {"post": op(
        "signin", "Sign in with identifier + password", ["auth"],
        {**resp_ok("#/components/schemas/AuthTokens"),
         **resp_err("400", "401", "403", "429", "500")},
        request_body=body("#/components/schemas/SigninRequest"),
        description="Returns access JWT (15 min) + rotating refresh token (httpOnly cookie for browsers). 401 on bad credentials, 403 if the email is unverified. Rate limit: 5/min/IP (burst 10).")}
    p[f"{base}/auth/refresh"] = {"post": op(
        "refresh", "Rotate refresh token", ["auth"],
        {**resp_ok("#/components/schemas/AuthTokens"),
         **resp_err("401", "429", "500")},
        description="Rotating refresh: returns a new access token and a new refresh token; the old refresh token is revoked. Reuse of a revoked token revokes the whole token family. Refresh token supplied via httpOnly cookie (browser) or body — TODO (Phase 1): confirm the non-browser transport.")}
    p[f"{base}/auth/signout"] = {"post": op(
        "signout", "Sign out (revoke refresh token)", ["auth"],
        {**resp_ok("#/components/schemas/User", "Signed out. TODO (Phase 1): confirm the response payload — currently modelled as the signed-out user; may become an empty data object."),
         **resp_err("401", "500")},
        security=AUTH,
        description="Revokes the caller's refresh token(s). TODO (Phase 1): confirm whether the request body may carry {all_devices: true} for 'sign out everywhere'; the plan states sign-out-everywhere is a real operation but does not fix the parameter.")}
    p[f"{base}/auth/forgot-password"] = {"post": op(
        "forgotPassword", "Request password-reset token", ["auth"],
        {**resp_ok("#/components/schemas/User", "If the email exists, a reset email is sent. TODO (Phase 1): confirm the response payload — currently modelled as the user; may become an empty data object to avoid account enumeration."),
         **resp_err("400", "429", "500")},
        request_body=body("#/components/schemas/ForgotPasswordRequest"))}
    p[f"{base}/auth/reset-password"] = {"post": op(
        "resetPassword", "Reset password with token", ["auth"],
        {**resp_ok("#/components/schemas/User", "Password reset."),
         **resp_err("400", "404", "429", "500")},
        request_body=body("#/components/schemas/ResetPasswordRequest"),
        description="Token flow, single-use, 1h expiry.")}
    p[f"{base}/auth/google"] = {"get": op(
        "googleSignin", "Start Google OAuth2 flow", ["auth"],
        {"302": {"description": "Redirect to Google's authorization endpoint."},
         **resp_err("500")},
        description="OAuth2 code flow entry point. TODO (Phase 1): confirm the redirect target and state handling; the existing OAuth client is to be reused with redirect URIs updated to the gateway (open decision 4 in the plan).")}
    p[f"{base}/auth/google/callback"] = {"get": op(
        "googleCallback", "Google OAuth2 callback", ["auth"],
        {**resp_ok("#/components/schemas/AuthTokens", "Google account linked or user created; same token pair as sign-in."),
         **resp_err("400", "401", "500")},
        parameters=[{"name": "code", "in": "query", "required": True, "schema": {"type": "string"}},
                    {"name": "state", "in": "query", "required": True, "schema": {"type": "string"}}],
        description="Links or creates the user; Google accounts are verified by definition.")}
    p[f"{base}/me"] = {
        "get": op("getMe", "Current user", ["me"],
                  {**resp_ok("#/components/schemas/MeResponse"),
                   **resp_err("401", "500")}, security=AUTH,
                  description="id, name, email, role, enrolled programme slugs, staff flag."),
        "patch": op("updateMe", "Update own profile (name)", ["me"],
                    {**resp_ok("#/components/schemas/User"),
                     **resp_err("400", "401", "500")}, security=AUTH,
                    request_body=body("#/components/schemas/UpdateProfileRequest")),
    }
    p[f"{base}/me/change-password"] = {"post": op(
        "changePassword", "Change own password", ["me"],
        {**resp_ok("#/components/schemas/User", "Password changed."),
         **resp_err("400", "401", "500")}, security=AUTH,
        request_body=body("#/components/schemas/ChangePasswordRequest"))}
    p[f"{base}/admin/users"] = {"get": op(
        "listUsers", "List users (admin)", ["admin"],
        {**resp_ok("#/components/schemas/User", paged=True), **resp_err("401", "403", "500")},
        security=AUTH, parameters=PAGED_PARAMS,
        description=ADMIN_NOTE)}
    p[f"{base}/admin/users/{{id}}"] = {"patch": op(
        "updateUser", "Update a user (role/access) (admin)", ["admin"],
        {**resp_ok("#/components/schemas/User"), **resp_err("400", "401", "403", "404", "500")},
        security=AUTH,
        parameters=[{"name": "id", "in": "path", "required": True, "schema": UUID}],
        request_body=body("#/components/schemas/UpdateUserRequest"),
        description=ADMIN_NOTE)}
    p[f"{base}/admin/users/{{id}}/permissions"] = {
        "get": op("getUserPermissions", "Get a user's permission grants (admin)", ["admin"],
                  {**resp_ok("#/components/schemas/StaffPermission", paged=True),
                   **resp_err("401", "403", "404", "500")}, security=AUTH,
                  parameters=[{"name": "id", "in": "path", "required": True, "schema": UUID}] + PAGED_PARAMS,
                  description=ADMIN_NOTE),
        "put": op("setUserPermissions", "Replace a user's permission grants (admin)", ["admin"],
                  {**resp_ok("#/components/schemas/StaffPermission", paged=True),
                   **resp_err("400", "401", "403", "404", "500")}, security=AUTH,
                  parameters=[{"name": "id", "in": "path", "required": True, "schema": UUID}],
                  request_body=body("#/components/schemas/SetPermissionsRequest"),
                  description=ADMIN_NOTE + " Only ADMIN grants or revokes. Every grant change is written to the audit log (platform service) and emits permissions.changed."),
    }
    return p

dump("identity.yaml", spec("identity", "Ruqqi Academy Identity API", 8081, id_paths(), IDENTITY_SCHEMAS))

# ---------------------------------------------------------------- catalogue
CATALOGUE_SCHEMAS = {
    "Programme": {"type": "object",
                  "required": ["id", "slug", "title", "description", "price", "published", "ordering"],
                  "properties": {
                      "id": UUID, "slug": {"type": "string"}, "title": {"type": "string"},
                      "description": {"type": "string"},
                      "price": {"type": "number", "description": "NUMERIC(10,2), major units. Currency is a global pricing setting (commerce)."},
                      "published": {"type": "boolean"}, "ordering": {"type": "integer"},
                      "module_count": {"type": "integer", "description": "Computed: number of courses in the programme."},
                      "session_count": {"type": "integer", "description": "Computed: number of lessons across its courses."},
                      "created_at": TS, "updated_at": TS}},
    "CapstoneSummary": {"type": "object",
                        "description": "Phase 2 decision: the programme page's capstone summary is the last module by ordering, with its title/description and lesson count. Milestone data is Phase 3 — there is no milestone count in this shape yet.",
                        "required": ["course_id", "code", "slug", "title", "description"],
                        "properties": {
                            "course_id": UUID, "code": {"type": "string"}, "slug": {"type": "string"},
                            "title": {"type": "string"}, "description": {"type": "string"},
                            "lesson_count": {"type": "integer"}}},
    "ProgrammeDetail": {"type": "object",
                        "description": "GET /programmes/{slug} response (Phase 2 decision): the programme fields, plus modules[] (each course with its lesson_count, ordered by ordering) and capstone (the last module by ordering, or null when the programme has no modules).",
                        "required": ["id", "slug", "title", "description", "price", "published", "ordering"],
                        "properties": {
                            "id": UUID, "slug": {"type": "string"}, "title": {"type": "string"},
                            "description": {"type": "string"},
                            "price": {"type": "number", "description": "NUMERIC(10,2), major units. Currency is a global pricing setting (commerce)."},
                            "published": {"type": "boolean"}, "ordering": {"type": "integer"},
                            "module_count": {"type": "integer", "description": "Computed: number of courses in the programme."},
                            "session_count": {"type": "integer", "description": "Computed: number of lessons across its courses."},
                            "modules": {"type": "array", "items": {"$ref": "#/components/schemas/Course"}},
                            "capstone": {"$ref": "#/components/schemas/CapstoneSummary"},
                            "created_at": TS, "updated_at": TS}},
    "ProgrammeInput": {"type": "object", "required": ["slug", "title"],
                       "properties": {"slug": {"type": "string"}, "title": {"type": "string"},
                                      "description": {"type": "string"}, "price": {"type": "number"},
                                      "published": {"type": "boolean"}, "ordering": {"type": "integer"}}},
    "Course": {"type": "object",
               "required": ["id", "programme_id", "code", "slug", "title", "description"],
               "properties": {
                   "id": UUID, "programme_id": UUID,
                   "code": {"type": "string", "description": "e.g. GO101"},
                   "slug": {"type": "string", "description": "e.g. go101"},
                   "title": {"type": "string"}, "description": {"type": "string"},
                   "topics": {"type": "string"}, "semester": {"type": "integer"},
                   "block": {"type": "integer"}, "slot": {"type": "string"},
                   "ordering": {"type": "integer"}, "published": {"type": "boolean"},
                   "lesson_count": {"type": "integer"},
                   "progress_summary": {"type": ["object", "null"],
                       "description": "Phase 2 decision: always null until Phase 3 (learning owns progress). When populated (Phase 3), the shape is {completed: int, total: int, percent: number} for enrolled users; null otherwise."},
                   "created_at": TS, "updated_at": TS}},
    "CourseInput": {"type": "object", "required": ["programme_id", "code", "slug", "title"],
                    "properties": {"programme_id": UUID, "code": {"type": "string"}, "slug": {"type": "string"},
                                   "title": {"type": "string"}, "description": {"type": "string"},
                                   "topics": {"type": "string"}, "semester": {"type": "integer"},
                                   "block": {"type": "integer"}, "slot": {"type": "string"},
                                   "ordering": {"type": "integer"}, "published": {"type": "boolean"}}},
    "Video": {"type": "object", "properties": {"title": {"type": "string"}, "url": {"type": "string", "format": "uri"}}},
    "Lesson": {"type": "object", "required": ["id", "course_id", "number", "title", "body", "published"],
               "properties": {
                   "id": UUID, "course_id": UUID, "number": {"type": "integer"},
                   "title": {"type": "string"}, "body": {"type": "string", "description": "Markdown lesson content, imported from the content files."},
                   "videos": {"type": "array", "items": {"$ref": "#/components/schemas/Video"}},
                   "published": {"type": "boolean"}}},
    "LessonInput": {"type": "object", "required": ["number", "title", "body"],
                    "properties": {"number": {"type": "integer"}, "title": {"type": "string"},
                                   "body": {"type": "string"},
                                   "videos": {"type": "array", "items": {"$ref": "#/components/schemas/Video"}},
                                   "published": {"type": "boolean"}}},
    "CourseDocument": {"type": "object",
                       "required": ["id", "course_id", "kind", "title", "body"],
                       "properties": {
                           "id": UUID, "course_id": UUID,
                           "kind": {"type": "string", "enum": ["overview", "quizzes", "project", "exam", "appendices"]},
                           "title": {"type": "string"}, "body": {"type": "string", "description": "Markdown."},
                           "ordering": {"type": "integer"}, "published": {"type": "boolean"}}},
    "DocumentInput": {"type": "object", "required": ["title", "body"],
                      "properties": {"kind": {"type": "string", "enum": ["overview", "quizzes", "project", "exam", "appendices"]},
                                     "title": {"type": "string"}, "body": {"type": "string"},
                                     "ordering": {"type": "integer"}, "published": {"type": "boolean"},
                                     "course_id": UUID, "programme_id": UUID,
                                     "slug": {"type": "string", "description": "Required for programme documents (e.g. master-plan)."}}},
    "ProgrammeDocument": {"type": "object",
                          "required": ["id", "programme_id", "slug", "title", "body"],
                          "properties": {
                              "id": UUID, "programme_id": UUID,
                              "slug": {"type": "string", "description": "e.g. master-plan, study-calendar"},
                              "title": {"type": "string"}, "body": {"type": "string", "description": "Markdown."},
                              "ordering": {"type": "integer"}, "published": {"type": "boolean"}}},
    "Pathway": {"type": "object", "required": ["id", "slug", "school", "title", "overview"],
                "properties": {
                    "id": UUID, "slug": {"type": "string"},
                    "school": {"type": "string", "enum": ["Engineering", "Creator", "Marketing", "Business", "Career"]},
                    "title": {"type": "string"}, "overview": {"type": "string"},
                    "outcomes": {"type": "array", "items": {"type": "string"}},
                    "published": {"type": "boolean"}, "ordering": {"type": "integer"},
                    "created_at": TS, "updated_at": TS}},
    "SearchResults": {"type": "object",
                      "description": "Phase 2 decision: results are grouped by type (programmes, courses, lessons, pathways, articles) and ordered by ordering/number within each group; there is no relevance ranking. Title search (ILIKE) over published rows only; limit caps each group.",
                      "properties": {
                          "query": {"type": "string"},
                          "programmes": {"type": "array", "items": {"$ref": "#/components/schemas/Programme"}},
                          "courses": {"type": "array", "items": {"$ref": "#/components/schemas/Course"}},
                          "lessons": {"type": "array", "items": {"$ref": "#/components/schemas/Lesson"}},
                          "pathways": {"type": "array", "items": {"$ref": "#/components/schemas/Pathway"}},
                          "articles": {"type": "array", "items": {"type": "object"},
                                       "description": "Blog-article hits. Always an empty array in Phase 2: articles belong to the content service (Phase 5) and the catalogue never reads blog rows directly."}}},
    "PublishToggleRequest": {"type": "object", "required": ["published"],
                             "properties": {"published": {"type": "boolean"}}},
}

def cat_paths():
    p = {}
    b = "/api/v1/catalogue"
    slug = {"name": "slug", "in": "path", "required": True, "schema": {"type": "string"}}
    staff = "Requires ADMIN role or MANAGE_COURSES grant scoped to the programme (programme_id = the programme, or null for all programmes). Service re-checks the grant against the resource; the gateway also enforces its route policy."
    p[f"{b}/programmes"] = {
        "get": op("listProgrammes", "List programmes (public)", ["programmes"],
                  {**resp_ok("#/components/schemas/Programme", paged=True), **resp_err("429", "500")},
                  parameters=PAGED_PARAMS,
                  description="Public, with price/currency, module/session counts. Unpublished programmes are not listed."),
        "post": op("createProgramme", "Create a programme (staff)", ["programmes"],
                   {**resp_ok("#/components/schemas/Programme", status="201"), **resp_err("400", "401", "403", "500")},
                   security=AUTH, request_body=body("#/components/schemas/ProgrammeInput"), description=staff),
    }
    p[f"{b}/programmes/{{slug}}"] = {
        "get": op("getProgramme", "Programme + module list + counts + capstone summary (public)", ["programmes"],
                  {**resp_ok("#/components/schemas/ProgrammeDetail"), **resp_err("404", "429", "500")},
                  parameters=[slug],
                  description="Public sales-page data. Phase 2 decision: the response is a ProgrammeDetail — the programme fields plus modules[] (each course with its lesson_count, ordered by ordering) and capstone (the last module by ordering, with its title/description and lesson count; null when the programme has no modules). Milestone data is Phase 3."),
        "put": op("updateProgramme", "Update a programme (staff)", ["programmes"],
                  {**resp_ok("#/components/schemas/Programme"), **resp_err("400", "401", "403", "404", "500")},
                  security=AUTH, parameters=[slug], request_body=body("#/components/schemas/ProgrammeInput"), description=staff),
        "delete": op("deleteProgramme", "Unpublish a programme (staff)", ["programmes"],
                     {**resp_ok("#/components/schemas/Programme", "Unpublished programme (published=false), returned with HTTP 200. Catalogue rows are never hard-deleted (schema doc §0: unpublished, never deleted)."),
                      **resp_err("401", "403", "404", "500")},
                     security=AUTH, parameters=[slug], description=staff),
    }
    p[f"{b}/programmes/{{slug}}/publish"] = {"patch": op(
        "toggleProgrammePublish", "Publish/unpublish a programme (staff)", ["programmes"],
        {**resp_ok("#/components/schemas/Programme"), **resp_err("400", "401", "403", "404", "500")},
        security=AUTH, parameters=[slug], request_body=body("#/components/schemas/PublishToggleRequest"), description=staff)}
    p[f"{b}/programmes/{{slug}}/documents/{{docSlug}}"] = {"get": op(
        "getProgrammeDocument", "Member document (authenticated + enrolled, or admin override)", ["documents"],
        {**resp_ok("#/components/schemas/ProgrammeDocument"), **resp_err("401", "403", "404", "500")},
        security=AUTH, parameters=[slug, {"name": "docSlug", "in": "path", "required": True, "schema": {"type": "string"}}],
        description="One of the six programme docs (e.g. master-plan). Enrolment is resolved from the token's enrolled[] claim.")}
    p[f"{b}/programmes/{{slug}}/preview/{{n}}"] = {"get": op(
        "getPreviewLesson", "Public preview lesson (n = 1, 2)", ["lessons"],
        {**resp_ok("#/components/schemas/Lesson"), **resp_err("404", "429", "500")},
        parameters=[slug, {"name": "n", "in": "path", "required": True,
                           "schema": {"type": "integer", "enum": [1, 2]}}],
        description="Public previews 1–2 of the first module only; n = 3+ is 404.")}
    p[f"{b}/courses"] = {"post": op(
        "createCourse", "Create a module (staff)", ["courses"],
        {**resp_ok("#/components/schemas/Course", status="201"), **resp_err("400", "401", "403", "500")},
        security=AUTH, request_body=body("#/components/schemas/CourseInput"), description=staff)}
    p[f"{b}/courses/{{slug}}"] = {
        "get": op("getCourse", "Module overview (authenticated)", ["courses"],
                  {**resp_ok("#/components/schemas/Course"), **resp_err("401", "403", "404", "500")},
                  security=AUTH, parameters=[slug],
                  description="Enrolled users get a progress summary inline (progress_summary) from Phase 3; in Phase 2 progress_summary is always null."),
        "put": op("updateCourse", "Update a module (staff)", ["courses"],
                  {**resp_ok("#/components/schemas/Course"), **resp_err("400", "401", "403", "404", "500")},
                  security=AUTH, parameters=[slug], request_body=body("#/components/schemas/CourseInput"), description=staff),
        "delete": op("deleteCourse", "Unpublish a module (staff)", ["courses"],
                     {**resp_ok("#/components/schemas/Course", "Unpublished module (published=false), returned with HTTP 200. Catalogue rows are never hard-deleted (schema doc §0)."),
                      **resp_err("401", "403", "404", "500")},
                     security=AUTH, parameters=[slug], description=staff),
    }
    p[f"{b}/courses/{{slug}}/publish"] = {"patch": op(
        "toggleCoursePublish", "Publish/unpublish a module (staff)", ["courses"],
        {**resp_ok("#/components/schemas/Course"), **resp_err("400", "401", "403", "404", "500")},
        security=AUTH, parameters=[slug], request_body=body("#/components/schemas/PublishToggleRequest"), description=staff)}
    p[f"{b}/courses/{{slug}}/lessons"] = {"post": op(
        "createLesson", "Create a lesson (staff)", ["lessons"],
        {**resp_ok("#/components/schemas/Lesson", status="201"), **resp_err("400", "401", "403", "500")},
        security=AUTH, parameters=[slug], request_body=body("#/components/schemas/LessonInput"), description=staff)}
    p[f"{b}/courses/{{slug}}/lessons/{{n}}"] = {
        "get": op("getLesson", "Lesson content (gated)", ["lessons"],
                  {**resp_ok("#/components/schemas/Lesson"), **resp_err("401", "403", "404", "500")},
                  security=AUTH,
                  parameters=[slug, {"name": "n", "in": "path", "required": True, "schema": {"type": "integer", "minimum": 1}}],
                  description="Gated: enrolled users, or preview n in {1,2} of the first module."),
        "put": op("updateLesson", "Update a lesson (staff)", ["lessons"],
                  {**resp_ok("#/components/schemas/Lesson"), **resp_err("400", "401", "403", "404", "500")},
                  security=AUTH,
                  parameters=[slug, {"name": "n", "in": "path", "required": True, "schema": {"type": "integer", "minimum": 1}}],
                  request_body=body("#/components/schemas/LessonInput"), description=staff),
        "delete": op("deleteLesson", "Unpublish a lesson (staff)", ["lessons"],
                     {**resp_ok("#/components/schemas/Lesson", "Unpublished lesson (published=false), returned with HTTP 200. Catalogue rows are never hard-deleted (schema doc §0)."),
                      **resp_err("401", "403", "404", "500")},
                     security=AUTH,
                     parameters=[slug, {"name": "n", "in": "path", "required": True, "schema": {"type": "integer", "minimum": 1}}],
                     description=staff),
    }
    p[f"{b}/courses/{{slug}}/lessons/{{n}}/publish"] = {"patch": op(
        "toggleLessonPublish", "Publish/unpublish a lesson (staff)", ["lessons"],
        {**resp_ok("#/components/schemas/Lesson"), **resp_err("400", "401", "403", "404", "500")},
        security=AUTH,
        parameters=[slug, {"name": "n", "in": "path", "required": True, "schema": {"type": "integer", "minimum": 1}}],
        request_body=body("#/components/schemas/PublishToggleRequest"), description=staff)}
    p[f"{b}/courses/{{slug}}/documents"] = {"post": op(
        "createCourseDocument", "Create a course document (staff)", ["documents"],
        {**resp_ok("#/components/schemas/CourseDocument", status="201"), **resp_err("400", "401", "403", "500")},
        security=AUTH, parameters=[slug], request_body=body("#/components/schemas/DocumentInput"), description=staff)}
    p[f"{b}/documents/{{id}}"] = {
        "put": op("updateDocument", "Update a document (staff)", ["documents"],
                  {**resp_ok("#/components/schemas/CourseDocument"), **resp_err("400", "401", "403", "404", "500")},
                  security=AUTH, parameters=[{"name": "id", "in": "path", "required": True, "schema": UUID}],
                  request_body=body("#/components/schemas/DocumentInput"),
                  description=staff + " PUT /documents/{id} covers course documents only. Programme documents have NO update route in Phase 2."),
        "delete": op("deleteDocument", "Unpublish a document (staff)", ["documents"],
                     {**resp_ok("#/components/schemas/CourseDocument", "Unpublished course document (published=false), returned with HTTP 200. Catalogue rows are never hard-deleted (schema doc §0)."),
                      **resp_err("401", "403", "404", "500")},
                     security=AUTH, parameters=[{"name": "id", "in": "path", "required": True, "schema": UUID}], description=staff),
    }
    p[f"{b}/search"] = {"get": op(
        "search", "Title search across programmes, courses, lessons, pathways, articles", ["search"],
        {**resp_ok("#/components/schemas/SearchResults"), **resp_err("400", "429", "500")},
        parameters=[{"name": "q", "in": "query", "required": True, "schema": {"type": "string", "minLength": 1},
                     "description": "Search string (title search)."}] + PAGED_PARAMS,
        description="Public. Phase 2 decision: results are grouped by type and ordered by ordering/number within each group (no relevance ranking); articles is always an empty array — blog-article hits belong to the content service (Phase 5).")}
    p[f"{b}/pathways"] = {"get": op(
        "listPathways", "List pathways (public)", ["pathways"],
        {**resp_ok("#/components/schemas/Pathway", paged=True), **resp_err("429", "500")},
        parameters=PAGED_PARAMS,
        description="Public. Pathways live in the catalogue service (plan §4.6); moved here from the content API in Phase 2. Unpublished pathways are not listed.")}
    p[f"{b}/pathways/{{slug}}"] = {"get": op(
        "getPathway", "Pathway page data (public)", ["pathways"],
        {**resp_ok("#/components/schemas/Pathway"), **resp_err("404", "429", "500")},
        parameters=[slug],
        description="Public. Pathway page data + interest form target. Moved here from the content API in Phase 2 (plan §4.6).")}
    return p

dump("catalogue.yaml", spec("catalogue", "Ruqqi Academy Catalogue API", 8082, cat_paths(), CATALOGUE_SCHEMAS))

# ---------------------------------------------------------------- learning
LEARNING_SCHEMAS = {
    "Enrolment": {"type": "object", "required": ["id", "user_id", "programme_id", "created_at"],
                  "properties": {"id": UUID, "user_id": UUID, "programme_id": UUID,
                                 "order_id": {"type": ["string", "null"], "format": "uuid",
                                              "description": "Null for manual grants."},
                                 "granted_by": {"type": ["string", "null"], "format": "uuid",
                                                "description": "Admin user id for manual grants."},
                                 "created_at": TS}},
    "ResumeTarget": {"type": "object",
                     "properties": {"programme_slug": {"type": "string"}, "course_slug": {"type": "string"},
                                    "lesson_number": {"type": "integer"}, "lesson_title": {"type": "string"},
                                    "lesson_url": {"type": "string"}}},
    "ProgrammeProgressSummary": {"type": "object",
                                 "properties": {"programme_slug": {"type": "string"},
                                                "progress_percent": {"type": "number"},
                                                "completed_sessions": {"type": "integer"},
                                                "total_sessions": {"type": "integer"},
                                                "current_lesson": {"$ref": "#/components/schemas/ResumeTarget"}}},
    "Dashboard": {"type": "object",
                  "description": "TODO (Phase 3): full dashboard response shape is not specified in the plan beyond 'resume target (next incomplete session), per-programme progress %, current lesson, capstone + certificate state'. Fields below are the skeleton; refine against the dashboard design pass.",
                  "properties": {
                      "resume_target": {"$ref": "#/components/schemas/ResumeTarget"},
                      "programmes": {"type": "array", "items": {"$ref": "#/components/schemas/ProgrammeProgressSummary"}},
                      "capstone_state": {"type": "object", "description": "TODO (Phase 3): capstone state shape (milestones done, graded or not)."},
                      "certificate_state": {"type": "object", "description": "TODO (Phase 3): certificate state shape. Certificates are a post-launch iteration; this field is a placeholder and must not be assumed to mean certificates exist."}}},
    "ModuleProgress": {"type": "object",
                       "properties": {"course_slug": {"type": "string"}, "course_title": {"type": "string"},
                                      "completed_sessions": {"type": "integer"}, "total_sessions": {"type": "integer"},
                                      "progress_percent": {"type": "number"}}},
    "ProgrammeProgress": {"type": "object",
                          "properties": {"programme_slug": {"type": "string"},
                                         "modules": {"type": "array", "items": {"$ref": "#/components/schemas/ModuleProgress"}}}},
    "SessionProgress": {"type": "object", "required": ["lesson_id", "completed_at"],
                        "properties": {"lesson_id": UUID, "completed_at": TS}},
    "MilestoneProgress": {"type": "object", "required": ["milestone_key", "done"],
                          "properties": {"milestone_key": {"type": "string", "description": "e.g. go101-week-2 / capstone milestone ids"},
                                         "done": {"type": "boolean"}, "updated_at": TS}},
    "CourseScore": {"type": "object",
                    "required": ["id", "user_id", "course_id", "exercises", "quizzes", "project", "exam", "weighted_total", "passed"],
                    "properties": {
                        "id": UUID, "user_id": UUID, "course_id": UUID,
                        "course_slug": {"type": "string"},
                        "exercises": {"type": "number"}, "quizzes": {"type": "number"},
                        "project": {"type": "number"}, "exam": {"type": "number"},
                        "weighted_total": {"type": "number", "description": "Weighted 20/15/35/30; pass at 70. Probe: 80/70/90/60 -> 76, pass."},
                        "passed": {"type": "boolean"}, "updated_at": TS}},
    "ScoreInput": {"type": "object", "required": ["course_id", "component", "value"],
                   "properties": {
                       "course_id": UUID,
                       "component": {"type": "string", "enum": ["exercises", "quizzes", "project", "exam"]},
                       "value": {"type": "number", "minimum": 0, "maximum": 100,
                                 "description": "TODO (Phase 3): confirm the value scale and whether a write replaces the component score or records a single graded item; the plan names only 'graded items: exercise/quiz/project/exam'."}}},
    "CalendarDay": {"type": "object",
                    "description": "TODO (Phase 3): study-plan calendar shape is not specified in the plan beyond 'study plan derived from enrolment + progress'. Skeleton only.",
                    "properties": {"date": {"type": "string", "format": "date"},
                                   "sessions": {"type": "array", "items": {"type": "object"},
                                                "description": "Planned sessions for the day (lesson references)."}}},
}

def learn_paths():
    p = {}
    b = "/api/v1/learning"
    p[f"{b}/dashboard"] = {"get": op(
        "getDashboard", "Dashboard: resume target, per-programme progress, capstone + certificate state", ["dashboard"],
        {**resp_ok("#/components/schemas/Dashboard"), **resp_err("401", "500")}, security=AUTH)}
    p[f"{b}/programmes/{{slug}}/progress"] = {"get": op(
        "getProgrammeProgress", "Per-module progress for an enrolled user", ["progress"],
        {**resp_ok("#/components/schemas/ProgrammeProgress"), **resp_err("401", "403", "404", "500")},
        security=AUTH, parameters=[{"name": "slug", "in": "path", "required": True, "schema": {"type": "string"}}],
        description="403 when the caller is not enrolled in the programme (and has no owner override / admin override).")}
    p[f"{b}/sessions/{{lessonId}}/complete"] = {"post": op(
        "completeSession", "Mark a session complete (idempotent)", ["progress"],
        {**resp_ok("#/components/schemas/SessionProgress", status="201"), **resp_err("400", "401", "403", "404", "500")},
        security=AUTH,
        parameters=[{"name": "lessonId", "in": "path", "required": True, "schema": UUID}],
        description="Idempotent; validates enrolment first. Accepts an Idempotency-Key header for safe retries. Emits lesson.completed.")}
    p[f"{b}/milestones/{{id}}/complete"] = {"post": op(
        "completeMilestone", "Mark a milestone complete", ["progress"],
        {**resp_ok("#/components/schemas/MilestoneProgress", status="201"), **resp_err("400", "401", "403", "404", "500")},
        security=AUTH,
        parameters=[{"name": "id", "in": "path", "required": True,
                     "schema": {"type": "string", "description": "Milestone key, e.g. go101-week-2, or milestone id — TODO (Phase 3): confirm whether the path segment is the key or a UUID."}}],
        description="Emits milestone.completed.")}
    p[f"{b}/scores"] = {
        "get": op("listScores", "Enrolled courses with component breakdown + pass state", ["scores"],
                  {**resp_ok("#/components/schemas/CourseScore", paged=True), **resp_err("401", "500")},
                  security=AUTH, parameters=PAGED_PARAMS,
                  description="The /scores page, as an API."),
        "post": op("submitScore", "Record a graded item (exercise/quiz/project/exam)", ["scores"],
                   {**resp_ok("#/components/schemas/CourseScore", status="201"), **resp_err("400", "401", "403", "404", "500")},
                   security=AUTH, request_body=body("#/components/schemas/ScoreInput"),
                   description="Writes go through the existing weighted-score rules (20/15/35/30, 70% pass). Emits course.passed when the threshold is crossed and capstone.graded for capstone items. TODO (Phase 3): confirm who may write scores — the plan does not state whether learners self-report or only staff/graders write."),
    }
    p[f"{b}/calendar"] = {"get": op(
        "getCalendar", "Study plan derived from enrolment + progress", ["calendar"],
        {**resp_ok("#/components/schemas/CalendarDay", paged=True), **resp_err("401", "500")},
        security=AUTH, parameters=PAGED_PARAMS)}
    return p

dump("learning.yaml", spec("learning", "Ruqqi Academy Learning API", 8083, learn_paths(), LEARNING_SCHEMAS))

# ---------------------------------------------------------------- commerce
COMMERCE_SCHEMAS = {
    "Pricing": {"type": "object", "required": ["programme_slug", "price", "currency"],
                "properties": {
                    "programme_slug": {"type": "string"},
                    "price": {"type": "number", "description": "NUMERIC(10,2), major units."},
                    "currency": {"type": "string", "description": "From the global pricing setting (USD today)."},
                    "active_discounts": {"type": "array", "items": {"$ref": "#/components/schemas/DiscountCode"},
                                         "description": "Active discount codes scoped to this programme (or global)."}}},
    "Order": {"type": "object",
              "required": ["id", "user_id", "programme_id", "subtotal", "discount_amount", "total", "currency", "status"],
              "properties": {
                  "id": UUID, "user_id": UUID, "programme_id": UUID,
                  "subtotal": {"type": "number"}, "discount_code_id": {"type": ["string", "null"], "format": "uuid"},
                  "discount_amount": {"type": "number"}, "total": {"type": "number"},
                  "currency": {"type": "string"},
                  "status": {"type": "string", "enum": ["PENDING_PAYMENT", "COMPLETED"]},
                  "idempotency_key": {"type": ["string", "null"]},
                  "created_at": TS}},
    "DiscountCode": {"type": "object",
                     "required": ["id", "code", "type", "value", "active", "redeemed_count"],
                     "properties": {
                         "id": UUID, "code": {"type": "string"},
                         "type": {"type": "string", "enum": ["PERCENT", "FIXED"]},
                         "value": {"type": "number", "description": "PERCENT: 0-100; FIXED: major units."},
                         "programme_id": {"type": ["string", "null"], "format": "uuid",
                                          "description": "Null = every programme."},
                         "active": {"type": "boolean"}, "expires_at": {"type": ["string", "null"], "format": "date-time"},
                         "max_redemptions": {"type": ["integer", "null"]},
                         "redeemed_count": {"type": "integer"}, "created_at": TS}},
    "DiscountCreateRequest": {"type": "object", "required": ["code", "type", "value"],
                              "properties": {
                                  "code": {"type": "string"}, "type": {"type": "string", "enum": ["PERCENT", "FIXED"]},
                                  "value": {"type": "number"},
                                  "programme_id": {"type": "string", "format": "uuid"},
                                  "active": {"type": "boolean"}, "expires_at": {"type": "string", "format": "date-time"},
                                  "max_redemptions": {"type": "integer"}}},
    "CheckoutValidateRequest": {"type": "object", "required": ["programme_slug", "code"],
                                "properties": {"programme_slug": {"type": "string"}, "code": {"type": "string"}}},
    "CheckoutValidateResponse": {"type": "object",
                                 "required": ["valid", "discount_amount", "total"],
                                 "properties": {
                                     "valid": {"type": "boolean"},
                                     "discount_amount": {"type": "number"},
                                     "total": {"type": "number"},
                                     "currency": {"type": "string"},
                                     "message": {"type": "string", "description": "Reason when invalid (expired, max redemptions reached, wrong scope, inactive)."}}},
    "CheckoutCompleteRequest": {"type": "object", "required": ["programme_slug"],
                                "properties": {
                                    "programme_slug": {"type": "string"},
                                    "discount_code": {"type": "string"},
                                    "idempotency_key": {"type": "string",
                                        "description": "Safe-retry key. Also accepted as the Idempotency-Key header; TODO (Phase 4): confirm which transport is canonical — the plan names the header."}}},
}

def commerce_paths():
    p = {}
    b = "/api/v1/commerce"
    pricing_staff = "Requires ADMIN role or MANAGE_PRICING grant."
    p[f"{b}/programmes/{{slug}}/pricing"] = {"get": op(
        "getPricing", "Price, currency, active discounts for a programme", ["pricing"],
        {**resp_ok("#/components/schemas/Pricing"), **resp_err("404", "429", "500")},
        parameters=[{"name": "slug", "in": "path", "required": True, "schema": {"type": "string"}}],
        description="Public.")}
    p[f"{b}/checkout/validate"] = {"post": op(
        "validateCheckout", "Discount code check (expiry, max redemptions, scope)", ["checkout"],
        {**resp_ok("#/components/schemas/CheckoutValidateResponse"), **resp_err("400", "401", "404", "500")},
        security=AUTH, request_body=body("#/components/schemas/CheckoutValidateRequest"))}
    p[f"{b}/checkout/complete"] = {"post": op(
        "completeCheckout", "Create the order (free checkout today)", ["checkout"],
        {**resp_ok("#/components/schemas/Order", "Order created. Emits order.completed; learning creates the enrolment and platform logs the Purchase event.", status="201"),
         **resp_err("400", "401", "403", "404", "409", "500")},
        security=AUTH, request_body=body("#/components/schemas/CheckoutCompleteRequest"),
        description="Charge step is the isolated processCharge() seam (free today; Stripe wires in later — payment processing stays deferred until traction, per the owner's decision). Idempotent: a retried completion with the same idempotency key returns the original order, never a second enrolment. Commerce is per programme; one completed order opens the whole programme; modules are never gated individually. Requires a verified email (identity).")}
    p[f"{b}/admin/orders"] = {"get": op(
        "listOrders", "List orders (pricing staff)", ["admin"],
        {**resp_ok("#/components/schemas/Order", paged=True), **resp_err("401", "403", "500")},
        security=AUTH, parameters=PAGED_PARAMS, description=pricing_staff)}
    p[f"{b}/admin/discounts"] = {
        "get": op("listDiscounts", "List discount codes (pricing staff)", ["admin"],
                  {**resp_ok("#/components/schemas/DiscountCode", paged=True), **resp_err("401", "403", "500")},
                  security=AUTH, parameters=PAGED_PARAMS, description=pricing_staff),
        "post": op("createDiscount", "Create a discount code (pricing staff)", ["admin"],
                   {**resp_ok("#/components/schemas/DiscountCode", status="201"), **resp_err("400", "401", "403", "409", "500")},
                   security=AUTH, request_body=body("#/components/schemas/DiscountCreateRequest"),
                   description=pricing_staff + " TODO (Phase 4): update/deactivate routes for discount codes are not named in the plan; add PUT/DELETE /admin/discounts/{id} in Phase 4 if staff need them, or confirm codes are only deactivated via active=false on an update route."),
    }
    return p

dump("commerce.yaml", spec("commerce", "Ruqqi Academy Commerce API", 8084, commerce_paths(), COMMERCE_SCHEMAS))

# ---------------------------------------------------------------- content
CONTENT_SCHEMAS = {
    "BlogPost": {"type": "object",
                 "required": ["id", "slug", "title", "excerpt", "body", "category", "author", "status", "read_minutes"],
                 "properties": {
                     "id": UUID, "slug": {"type": "string"}, "title": {"type": "string"},
                     "excerpt": {"type": "string"}, "body": {"type": "string", "description": "Markdown."},
                     "category": {"type": "string", "description": "Engineering | Creator | Marketing | Business."},
                     "author": {"type": "string", "default": "Ruqqi Academy"},
                     "status": {"type": "string", "enum": ["draft", "published"]},
                     "published_at": {"type": ["string", "null"], "format": "date-time"},
                     "read_minutes": {"type": "integer"},
                     "seo_title": {"type": ["string", "null"]}, "seo_description": {"type": ["string", "null"]},
                     "cover_image": {"type": ["string", "null"]},
                     "created_at": TS, "updated_at": TS}},
    "BlogPostInput": {"type": "object", "required": ["slug", "title", "excerpt", "body", "category"],
                      "properties": {
                          "slug": {"type": "string"}, "title": {"type": "string"},
                          "excerpt": {"type": "string"}, "body": {"type": "string"},
                          "category": {"type": "string"},
                          "author": {"type": "string"},
                          "status": {"type": "string", "enum": ["draft", "published"],
                                     "description": "Publishing sets published_at and emits blog.published. Drafts are never served publicly."},
                          "read_minutes": {"type": "integer"},
                          "seo_title": {"type": "string"}, "seo_description": {"type": "string"},
                          "cover_image": {"type": "string"}}},
    "PathwayPage": {"type": "object", "required": ["id", "slug", "title", "overview"],
                    "properties": {
                        "id": UUID, "slug": {"type": "string"}, "title": {"type": "string"},
                        "overview": {"type": "string"},
                        "outcomes": {"type": "array", "items": {"type": "string"}},
                        "interest_form_target": {"type": "string",
                            "description": "TODO (Phase 5): confirm what the interest form submits to — the waitlist endpoint (programme = pathway slug) or a separate pathway-interest submission. The plan names the waitlist signup with programme slug OR pathway slug."}}},
    "SitePageBlock": {"type": "object", "properties": {"heading": {"type": "string"}, "body": {"type": "string"}}},
    "SitePage": {"type": "object", "required": ["id", "slug", "title", "blocks"],
                 "properties": {"id": UUID,
                                "slug": {"type": "string", "description": "faq | why-ruqqi | about | contact"},
                                "title": {"type": "string"},
                                "blocks": {"type": "array", "items": {"$ref": "#/components/schemas/SitePageBlock"},
                                           "description": "Structured copy [{heading, body}, ...]."},
                                "updated_at": TS}},
    "SitePageInput": {"type": "object",
                      "properties": {"title": {"type": "string"},
                                     "blocks": {"type": "array", "items": {"$ref": "#/components/schemas/SitePageBlock"}}}},
    "WaitlistSignup": {"type": "object", "required": ["id", "email", "programme", "created_at"],
                       "properties": {"id": UUID, "email": {"type": "string", "format": "email"},
                                      "programme": {"type": "string", "description": "Programme slug OR pathway slug."},
                                      "created_at": TS}},
    "WaitlistRequest": {"type": "object", "required": ["email", "programme"],
                        "properties": {"email": {"type": "string", "format": "email"},
                                       "programme": {"type": "string"}}},
}

def content_paths():
    p = {}
    b = "/api/v1/content"
    admin = "Requires ADMIN role or MANAGE_COURSES grant (blog/pages are content-admin work; TODO (Phase 5): confirm the exact grant for blog and site-page writes — the plan names the routes as 'Admin' without fixing the grant)."
    p[f"{b}/blog"] = {
        "get": op("listBlogPosts", "List published blog posts (public)", ["blog"],
                  {**resp_ok("#/components/schemas/BlogPost", paged=True), **resp_err("429", "500")},
                  parameters=PAGED_PARAMS,
                  description="Published posts only. Drafts are never served publicly."),
        "post": op("createBlogPost", "Create a blog post (admin, starts as draft)", ["blog"],
                   {**resp_ok("#/components/schemas/BlogPost", status="201"), **resp_err("400", "401", "403", "409", "500")},
                   security=AUTH, request_body=body("#/components/schemas/BlogPostInput"),
                   description=admin + " Authoring flow: write in Markdown -> import as draft -> review -> publish."),
    }
    p[f"{b}/blog/feed"] = {"get": op(
        "getBlogFeed", "Blog RSS feed", ["blog"],
        {"200": {"description": "RSS 2.0 feed of published posts.",
                 "content": {"application/rss+xml": {"schema": {"type": "string"}}}},
         **resp_err("500")},
        description="Feeds the sitemap. TODO (Phase 5): confirm the feed format details (RSS 2.0 assumed; Atom not specified).")}
    p[f"{b}/blog/{{slug}}"] = {
        "get": op("getBlogPost", "Published blog post by slug (public)", ["blog"],
                  {**resp_ok("#/components/schemas/BlogPost"), **resp_err("404", "429", "500")},
                  parameters=[{"name": "slug", "in": "path", "required": True, "schema": {"type": "string"}}],
                  description="Published posts only."),
        "put": op("updateBlogPost", "Edit / publish a blog post (admin)", ["blog"],
                  {**resp_ok("#/components/schemas/BlogPost"), **resp_err("400", "401", "403", "404", "500")},
                  security=AUTH,
                  parameters=[{"name": "slug", "in": "path", "required": True, "schema": {"type": "string"}}],
                  request_body=body("#/components/schemas/BlogPostInput"),
                  description=admin + " Publish = set status to published; publish sets published_at and emits blog.published."),
    }
    p[f"{b}/pathways/{{slug}}"] = {"get": op(
        "getPathwayPage", "Pathway page data + interest form target (public)", ["pathways"],
        {**resp_ok("#/components/schemas/PathwayPage"), **resp_err("404", "429", "500")},
        parameters=[{"name": "slug", "in": "path", "required": True, "schema": {"type": "string"}}])}
    p[f"{b}/pages/{{slug}}"] = {
        "get": op("getSitePage", "Marketing-page copy (public)", ["pages"],
                  {**resp_ok("#/components/schemas/SitePage"), **resp_err("404", "429", "500")},
                  parameters=[{"name": "slug", "in": "path", "required": True,
                               "schema": {"type": "string", "enum": ["faq", "why-ruqqi", "about", "contact"]}}],
                  description="The dedicated pages (faq, why-ruqqi, about, contact) read from here, not from hardcoded page text. The /curriculum page also reads site-page copy from here."),
        "put": op("updateSitePage", "Update marketing-page copy (admin)", ["pages"],
                  {**resp_ok("#/components/schemas/SitePage"), **resp_err("400", "401", "403", "404", "500")},
                  security=AUTH,
                  parameters=[{"name": "slug", "in": "path", "required": True, "schema": {"type": "string"}}],
                  request_body=body("#/components/schemas/SitePageInput"), description=admin),
    }
    p[f"{b}/waitlist"] = {
        "post": op("joinWaitlist", "Join the waitlist", ["waitlist"],
                   {**resp_ok("#/components/schemas/WaitlistSignup", "Stored; confirmation sent. Emits waitlist.signed_up; platform logs the Lead event for Meta CAPI.", status="201"),
                    **resp_err("400", "409", "429", "500")},
                   request_body=body("#/components/schemas/WaitlistRequest"),
                   description="Public. {email, programme} -> validated, stored, confirmation. Duplicate email+programme returns 409 CONFLICT."),
        "get": op("exportWaitlist", "Export waitlist signups (admin)", ["waitlist"],
                  {**resp_ok("#/components/schemas/WaitlistSignup", paged=True), **resp_err("401", "403", "500")},
                  security=AUTH, parameters=PAGED_PARAMS, description=admin),
    }
    return p

dump("content.yaml", spec("content", "Ruqqi Academy Content API", 8085, content_paths(), CONTENT_SCHEMAS))

# ---------------------------------------------------------------- platform
PLATFORM_SCHEMAS = {
    "ActivityEvent": {"type": "object", "required": ["id", "type", "created_at"],
                      "properties": {
                          "id": UUID, "user_id": {"type": ["string", "null"], "format": "uuid"},
                          "type": {"type": "string", "description": "e.g. waitlist_signup, lesson.completed, order.completed"},
                          "metadata": {"type": "object", "additionalProperties": True},
                          "created_at": TS}},
    "AuditLogEntry": {"type": "object", "required": ["id", "actor_id", "action", "created_at"],
                      "properties": {
                          "id": UUID, "actor_id": UUID,
                          "action": {"type": "string", "description": "e.g. user.role_changed, discount.created"},
                          "target_type": {"type": ["string", "null"]},
                          "target_id": {"type": ["string", "null"], "format": "uuid"},
                          "details": {"type": "object", "additionalProperties": True},
                          "created_at": TS}},
    "Setting": {"type": "object", "required": ["key", "value"],
                "properties": {"key": {"type": "string", "description": "e.g. meta_pixel_id, resend_api_key, support_email"},
                               "value": {"type": "string"}, "updated_at": TS}},
    "SettingsUpdateRequest": {"type": "object", "required": ["settings"],
                              "properties": {"settings": {"type": "array", "items": {"$ref": "#/components/schemas/Setting"},
                                  "description": "TODO (Phase 5): confirm the update shape — key/value array assumed; the plan names only GET/PUT /admin/settings."}}},
    "Overview": {"type": "object",
                 "description": "TODO (Phase 5): full admin-overview shape is not specified in the plan beyond 'at-risk students, recent events, counts'. Skeleton only; refine against the admin overview screen.",
                 "properties": {
                     "counts": {"type": "object", "properties": {
                         "users": {"type": "integer"}, "enrolments": {"type": "integer"},
                         "orders": {"type": "integer"}, "at_risk_students": {"type": "integer"}}},
                     "at_risk_students": {"type": "array", "items": {"type": "object"}},
                     "recent_events": {"type": "array", "items": {"$ref": "#/components/schemas/ActivityEvent"}}}},
    "EventIngestRequest": {"type": "object", "required": ["event_id", "type", "payload"],
                           "properties": {
                               "event_id": UUID, "aggregate": {"type": "string"},
                               "aggregate_id": UUID, "type": {"type": "string"},
                               "payload": {"type": "object", "additionalProperties": True}}},
    "ContactSubmission": {"type": "object", "required": ["id", "name", "email", "message", "created_at"],
                          "properties": {"id": UUID, "name": {"type": "string"},
                                         "email": {"type": "string", "format": "email"},
                                         "message": {"type": "string"}, "created_at": TS}},
    "ContactRequest": {"type": "object", "required": ["name", "email", "message"],
                       "properties": {"name": {"type": "string"}, "email": {"type": "string", "format": "email"},
                                      "message": {"type": "string"}}},
}

def platform_paths():
    p = {}
    b = "/api/v1/platform"
    admin = "Requires ADMIN role or scoped grant (DEV_BACKEND/DEV_FRONTEND see the read-only system area + activity log; MANAGE_SETTINGS for settings writes)."
    p[f"{b}/admin/overview"] = {"get": op(
        "getAdminOverview", "Admin overview: at-risk students, recent events, counts", ["admin"],
        {**resp_ok("#/components/schemas/Overview"), **resp_err("401", "403", "500")},
        security=AUTH, description=admin)}
    p[f"{b}/admin/activity"] = {"get": op(
        "listActivity", "Event log, filterable (the feed Hermes reads)", ["admin"],
        {**resp_ok("#/components/schemas/ActivityEvent", paged=True), **resp_err("401", "403", "500")},
        security=AUTH,
        parameters=[{"name": "type", "in": "query", "required": False, "schema": {"type": "string"},
                     "description": "Filter by event type, e.g. lesson.completed."},
                    {"name": "user_id", "in": "query", "required": False, "schema": UUID,
                     "description": "Filter by user."}] + PAGED_PARAMS,
        description=admin)}
    p[f"{b}/events"] = {"post": op(
        "ingestEvent", "Internal event ingestion (services only)", ["events"],
        {**resp_ok("#/components/schemas/ActivityEvent", "Event persisted; fanned out to webhooks/email. TODO (Phase 5): confirm the response payload — currently modelled as the stored activity event.", status="201"),
         **resp_err("400", "401", "403", "500")},
        security=AUTH, request_body=body("#/components/schemas/EventIngestRequest"),
        description="Internal ingestion endpoint: services post their domain events here; platform persists + fans out to webhooks/email. TODO (Phase 5): confirm the auth mechanism for service-to-service calls (service token vs the same Bearer JWT).")}
    p[f"{b}/admin/settings"] = {
        "get": op("listSettings", "List settings (settings staff)", ["admin"],
                  {**resp_ok("#/components/schemas/Setting", paged=True), **resp_err("401", "403", "500")},
                  security=AUTH, parameters=PAGED_PARAMS,
                  description="Non-pricing settings (Meta Pixel, Resend, support email...). Pricing settings live in commerce."),
        "put": op("updateSettings", "Update settings (settings staff)", ["admin"],
                  {**resp_ok("#/components/schemas/Setting", paged=True), **resp_err("400", "401", "403", "500")},
                  security=AUTH, request_body=body("#/components/schemas/SettingsUpdateRequest"),
                  description="Requires MANAGE_SETTINGS grant."),
    }
    p[f"{b}/contact"] = {"post": op(
        "submitContact", "Contact form submission (public)", ["contact"],
        {**resp_ok("#/components/schemas/ContactSubmission", "Stored; routed to email dispatch (Resend).", status="201"),
         **resp_err("400", "429", "500")},
        request_body=body("#/components/schemas/ContactRequest"),
        description="The /contact form (frontend plan §4) submits here; contact_submissions is a platform-owned table. Email dispatch is owned by platform (Resend).")}
    return p

dump("platform.yaml", spec("platform", "Ruqqi Academy Platform API", 8086, platform_paths(), PLATFORM_SCHEMAS))
print("done")
