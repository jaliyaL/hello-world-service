# HelloWorld API Assignment

A simple Go web service with a `/hello-world` endpoint that responds based on the first letter of the `name` query parameter.

---

## Features

- Accepts a `name` query parameter: `/hello-world?name=Alice`
- Responds with `200 OK` and JSON message `"Hello <name>"` if first letter is A–M (case-insensitive)
- Responds with `400 Bad Request` and JSON error `"Invalid Input"` if first letter is N–Z or non-alphabetic
- Handles missing or empty `name` gracefully

## How to Run the Application

1. Ensure you have **Go 1.18+** installed.
2. Clone the repository:

```bash
git clone https://github.com/jaliyaL/hello-world-service.git
cd hello-world-service

3.	Build and run:
go run ./cmd/server

4.	Open your browser or use curl:
curl "http://localhost:8080/hello-world?name=Alice"

________________________________________
How to Run the Tests

Run all unit tests in verbose mode:
go test -v ./internal/hello
•	The tests cover all edge cases:
o	Names starting A–M and a–m
o	Names starting N–Z
o	Empty or missing name
o	Non-alphabetic first character
________________________________________

Assumptions Made
•	Only English letters (A–Z, a–z) are considered valid for the first character check.
•	Non-alphabetic characters immediately result in 400 Bad Request.
•	The API only accepts GET requests with query parameters.
•	Response JSON follows this structure:
{
  "message": "Hello Alice",
  "error": ""
}
•	Only one endpoint /hello-world is implemented as per the assignment.

```
