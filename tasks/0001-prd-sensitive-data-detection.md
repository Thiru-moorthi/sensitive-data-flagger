# PRD: Sensitive Data Detection Microservice

## Introduction/Overview

This document outlines the requirements for a Go-based microservice that detects sensitive data in arbitrary text content. The service will provide a REST API endpoint that accepts text content and returns the locations and values of any detected sensitive information, including Social Security Numbers (SSN), credit card numbers, and email addresses.

**Problem Statement:** Third-party integrations and client applications need a reliable way to detect sensitive data in user-generated content during real-time validation. This prevents accidental exposure or storage of sensitive information in logs, databases, or other systems.

**Goal:** Build a lightweight, performant API service that accurately identifies and reports the presence of sensitive data patterns in text content.

## Goals

1. Provide accurate detection of SSN, credit card numbers, and email addresses in arbitrary text
2. Return precise location information (character offsets) for all detected sensitive data
3. Minimize false positives through pattern validation (e.g., Luhn algorithm for credit cards)
4. Deliver a simple, well-documented REST API for easy integration
5. Ensure reliable performance for real-time validation use cases

## User Stories

1. **As a third-party application developer**, I want to send user-generated content to the API so that I can validate it doesn't contain sensitive data before processing it further.

2. **As a compliance officer**, I want to identify all instances of sensitive data in a text document so that I can ensure it's properly handled according to regulations.

3. **As a frontend application**, I want to receive precise offset locations of sensitive data so that I can highlight or warn users about the problematic content in real-time.

4. **As an integration developer**, I want clear API responses showing exactly what sensitive data was found and where so that I can take appropriate action based on the data type.

## Functional Requirements

### API Endpoint

1. The service must expose a REST API endpoint: `POST /api/v1/flagdata`

2. The API must accept JSON request body with the following structure:
   ```json
   {
     "content": "string"
   }
   ```

3. The API must return HTTP 200 with a JSON response body on successful detection:
   ```json
   {
     "flags": {
       "email": {
         "offsets": ["100-120", "130-140"],
         "text": ["email1@example.com", "email2@example.com"]
       },
       "cc": {
         "offsets": ["200-216"],
         "text": ["4532-1234-5678-9010"]
       },
       "ssn": {
         "offsets": ["300-311"],
         "text": ["123-45-6789"]
       }
     }
   }
   ```

4. When no sensitive data is found, the API must return an empty flags object:
   ```json
   {
     "flags": {}
   }
   ```

### Detection Requirements

5. The system must detect **Social Security Numbers (SSN)** in the following formats:
   - With dashes: `XXX-XX-XXXX`
   - Without dashes: `XXXXXXXXX`
   - The system must return the full SSN value as found in the content

6. The system must detect **credit card numbers** from all major providers:
   - Visa (starting with 4, 16 digits)
   - MasterCard (starting with 51-55 or 2221-2720, 16 digits)
   - American Express (starting with 34 or 37, 15 digits)
   - Discover (starting with 6011, 644-649, or 65, 16 digits)

7. The system must validate detected credit card numbers using the **Luhn algorithm** to reduce false positives

8. The system must detect **email addresses** following standard email format patterns (e.g., `user@domain.com`)

9. For each detected sensitive data item, the system must provide:
   - Character offset ranges in the format `"start-end"` (zero-indexed or one-indexed, to be determined during implementation)
   - The actual text value found

10. The system must detect and return **all instances** of sensitive data found in the content, not just the first occurrence

### Input Validation & Error Handling

11. The API must validate that the `content` field is present in the request body

12. The API must return HTTP 400 (Bad Request) with a descriptive error message when:
    - The request body is malformed JSON
    - The `content` field is missing
    - The content exceeds reasonable size limits (specific limit to be determined during implementation)

13. The API must return HTTP 500 (Internal Server Error) with an appropriate error message for unexpected server errors

14. Error responses must follow a consistent JSON structure:
    ```json
    {
      "error": "Description of what went wrong"
    }
    ```

### Performance Requirements

15. This is a **first iteration** with no specific scale or performance requirements. Basic functionality and correctness take priority over optimization.

16. The service should handle typical text content (documents, form inputs, chat messages) without significant delay

## Non-Goals (Out of Scope)

The following are explicitly **NOT** included in this initial version:

1. **Data masking or redaction** - The service only detects and reports sensitive data; it does not provide masked versions of the content
2. **Additional data types** - Only SSN, credit card, and email detection are supported. Phone numbers, IP addresses, API keys, etc., are out of scope
3. **Batch processing** - The API processes one content string per request; multiple contents in a single request are not supported
4. **Authentication or authorization** - No API key, OAuth, or other authentication mechanisms
5. **Rate limiting** - No built-in rate limiting for this version
6. **Data persistence** - The service does not store or log the content or scan results
7. **Asynchronous processing** - All processing is synchronous; no webhook or callback support
8. **Custom pattern configuration** - Detection patterns are hardcoded; users cannot provide custom regex patterns
9. **Internationalization** - Only US SSN format is supported (not Canadian SIN, UK National Insurance, etc.)
10. **Content size optimization** - No streaming or chunked processing for very large content

## Design Considerations

### API Design
- Follow RESTful conventions
- Use standard HTTP status codes
- Provide clear, actionable error messages
- Design response structure for easy parsing by client applications

### Data Structure
- Use arrays for offsets and text to maintain correspondence (first offset matches first text value)
- Offset format should be consistent and well-documented
- Consider zero-based indexing for offsets to align with most programming languages

## Technical Considerations

1. **Language:** Implement in Go (Golang) as specified
2. **Architecture:** Design as a standalone microservice that can run independently
3. **Regular Expressions:** Use Go's `regexp` package for pattern matching
4. **Luhn Algorithm:** Implement credit card validation using the Luhn checksum algorithm
5. **HTTP Framework:** Consider using standard library `net/http` or a lightweight framework like `chi` or `gorilla/mux`
6. **Testing:** Include unit tests for each detection type and edge cases
7. **Logging:** Implement basic logging for errors and service health (do not log sensitive content)
8. **Configuration:** Use environment variables for configurable settings (e.g., port, content size limits)

### Dependencies
- Minimal external dependencies preferred
- Standard library should be sufficient for most functionality

### Deployment
- Service should be containerizable (Docker)
- Should be stateless to support horizontal scaling in the future

## Success Metrics

1. **Detection Accuracy:**
   - Low false positive rate (< 5%) for credit card detection with Luhn validation
   - High true positive rate (> 95%) for well-formed SSN, credit card, and email patterns

2. **API Reliability:**
   - Service uptime > 99% in production
   - All valid requests return appropriate responses (no crashes or unhandled errors)

3. **Integration Success:**
   - Third-party integrations can successfully call the API and parse responses
   - Clear documentation enables integration within one day

4. **Performance (First Iteration Baseline):**
   - Establish baseline response times for typical content sizes
   - No timeout errors for content under 100KB

## Open Questions

1. **Offset Indexing:** Should character offsets be zero-based or one-based? (Recommend zero-based for consistency with most languages)

2. **Content Size Limit:** What is the maximum content size the API should accept? Recommend starting with 1MB and adjusting based on performance testing.

3. **SSN Format Ambiguity:** Should the service flag 9-digit numbers without dashes as potential SSNs, or require at least some formatting context to avoid false positives?

4. **Email Validation Depth:** Should email detection use basic pattern matching (e.g., `.*@.*\..*`) or more complex RFC-compliant validation?

5. **Credit Card Spacing:** Should the service detect credit card numbers with spaces (e.g., `4532 1234 5678 9010`) in addition to dashes and no separators?

6. **Overlapping Patterns:** How should the service handle content that could match multiple patterns (e.g., an email that contains digits matching a credit card pattern)?

7. **Monitoring & Metrics:** What observability requirements exist? Should the service expose health check endpoints or metrics endpoints (e.g., Prometheus)?

8. **Versioning Strategy:** The API is versioned as `/api/v1/`. What is the long-term API versioning and deprecation strategy?

---

**Document Version:** 1.0  
**Created:** October 22, 2025  
**Status:** Ready for Development

