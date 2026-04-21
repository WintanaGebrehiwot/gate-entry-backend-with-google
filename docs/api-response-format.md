Here’s a polished, ready-to-use documentation section that includes pagination cleanly.

---

# 📦 API Response Format (with Pagination)

All API responses follow a consistent structure to ensure predictability, scalability, and ease of integration.

---

## 🔧 Base Structure

```json id="resp_base_doc"
{
  "success": boolean,
  "message": string,
  "data": object | array | null,
  "error": object | null,
  "meta": {
    "timestamp": string,
    "requestId": string,
    "pagination": object (optional)
  }
}
```

---

## 📘 Field Definitions

### `success` (boolean)

Indicates whether the request was successful.

* `true` → Request completed successfully
* `false` → Request failed

---

### `message` (string)

A short, human-readable description of the result.

* Intended for UI display or logging
* Should be concise and non-technical

**Examples:**

* `"Request successful"`
* `"Users fetched successfully"`
* `"Invalid input"`

---

### `data` (object | array | null)

Contains the response payload.

* **object** → Single resource
* **array** → List of resources (paginated endpoints)
* **null** → When the request fails

---

### `error` (object | null)

Contains error details when a request fails.

* Present only when `success = false`
* Must be `null` when `success = true`

#### Error Object Structure

```json id="error_doc"
{
  "code": "string",
  "details": "string",
  "field": "string (optional)"
}
```

#### Fields

* `code` → Machine-readable error identifier
* `details` → Human-readable explanation
* `field` *(optional)* → Field associated with the error

---

### `meta` (object)

Contains additional metadata about the request.

#### Common Fields

* `timestamp` (string, ISO 8601 format)
* `requestId` (string, unique request identifier)

---

## 📄 Pagination

The `pagination` object is included **only for endpoints returning lists**.

### Pagination Structure

```json id="pagination_doc"
{
  "page": number,
  "limit": number,
  "totalItems": number,
  "totalPages": number,
  "hasNext": boolean,
  "hasPrev": boolean
}
```

### Field Definitions

* `page` → Current page number (1-based)
* `limit` → Number of items per page
* `totalItems` → Total number of records
* `totalPages` → Total number of pages
* `hasNext` → Indicates if a next page exists
* `hasPrev` → Indicates if a previous page exists

---

## ✅ Success Response Example (Paginated)

```json id="success_paginated_doc"
{
  "success": true,
  "message": "Users fetched successfully",
  "data": [
    {
      "id": 1,
      "name": "Abel"
    },
    {
      "id": 2,
      "name": "Sara"
    }
  ],
  "error": null,
  "meta": {
    "timestamp": "2026-04-21T12:00:00Z",
    "requestId": "req-201",
    "pagination": {
      "page": 1,
      "limit": 2,
      "totalItems": 10,
      "totalPages": 5,
      "hasNext": true,
      "hasPrev": false
    }
  }
}
```

---

## ❌ Error Response Example

```json id="error_response_doc"
{
  "success": false,
  "message": "Invalid request",
  "data": null,
  "error": {
    "code": "INVALID_INPUT",
    "details": "Email is required",
    "field": "email"
  },
  "meta": {
    "timestamp": "2026-04-21T12:00:00Z",
    "requestId": "req-202"
  }
}
```

---

## ⚠️ Best Practices

* Use appropriate HTTP status codes (e.g., 200, 400, 404, 500)
* Keep `data` strictly for successful responses
* Do not return empty strings for `error` — use `null` or a structured object
* Include `pagination` only for list endpoints
* Maintain consistent naming across all endpoints
* Avoid overloading `message` with technical details

---
