# Compliance Spec

**Spec ID**: compliance  
**Change ID**: performance-security-deploy  
**Status**: ADDED  
**Version**: 1.0

---

## ADDED Requirements

### COMP-001: Privacy Policy

**Description**: A GDPR-compliant privacy policy must be available and accessible.

**Acceptance Criteria**:
- Privacy policy page accessible at /privacy
- Available in DE, EN, ZH languages
- Contains data collection清单
- Contains user rights information
- Contains contact information for data controller
- Last update date visible

**Priority**: P0

**Privacy Policy Sections**:
```markdown
1. Data Controller Information
   - Company name and address
   - Contact email for privacy matters
   - Data Protection Officer contact (if applicable)

2. Data Collection
   - Personal data collected (name, email, phone)
   - Usage data (IP address, browser type)
   - Payment data (processed by Stripe)

3. Purpose of Processing
   - Order fulfillment
   - Account management
   - Marketing communications (with consent)

4. User Rights
   - Right to access
   - Right to rectification
   - Right to erasure
   - Right to data portability
   - Right to lodge complaint

5. Data Retention
   - How long data is stored
   - Criteria for retention period

6. Cookies
   - Types of cookies used
   - How to manage cookies
```

#### Scenario: Privacy Policy Accessible
**Given** a user visits /privacy
**When** the page loads
**Then** the complete privacy policy should be displayed

#### Scenario: Privacy Policy Language Selection
**Given** a user changes language to German
**When** viewing /privacy
**Then** the policy should be displayed in German

---

### COMP-002: Impressum (Legal Notice)

**Description**: German law requires an Impressum (legal notice) page.

**Acceptance Criteria**:
- Impressum page accessible at /impressum
- Available in DE and EN languages
- Contains all required German legal information
- Link in footer on all pages

**Priority**: P0

**Required Impressum Content**:
```markdown
1. Company Information (Angaben gemäß § 5 TMG)
   - Company name (GmbH/UG)
   - Legal address
   - Country

2. Representatives (Vertretungsberechtigte)
   - Managing director(s) name(s)
   - Commercial register number
   - Register court

3. Contact Information
   - Phone number
   - Email address
   - Postal address

4. VAT ID (if applicable)
   - Umsatzsteuer-Identifikationsnummer

5. Consumer Dispute Resolution
   - Link to EU ODR platform
   - Statement about willingness to resolve disputes
```

#### Scenario: Impressum Page Accessible
**Given** a user visits /impressum
**When** the page loads
**Then** all required legal information should be displayed

#### Scenario: Impressum Link Present
**Given** any page is loaded
**When** viewing the footer
**Then** a link to /impressum should be present

---

### COMP-003: Cookie Consent

**Description**: Users must be able to manage cookie preferences.

**Acceptance Criteria**:
- Cookie consent banner on first visit
- Options to accept/reject all cookies
- Granular cookie preferences
- Save preferences for future visits
- No non-essential cookies before consent

**Priority**: P1

**Cookie Categories**:
```typescript
interface CookiePreferences {
  necessary: boolean;  // Always required
  functional: boolean; // Language preferences, etc.
  analytics: boolean;  // Google Analytics, etc.
  marketing: boolean;  // Ad tracking, etc.
}
```

#### Scenario: Cookie Banner Displayed
**Given** a user visits for the first time
**When** the page loads
**Then** a cookie consent banner should be displayed

#### Scenario: User Rejects All Cookies
**Given** a user clicks "Reject All"
**When** preferences are saved
**Then** only necessary cookies should be set

#### Scenario: Preferences Remembered
**Given** a user has saved preferences
**When** returning to the site
**Then** the saved preferences should be respected

---

### COMP-004: Data Deletion

**Description**: Users must have the right to delete their data.

**Acceptance Criteria**:
- Data deletion option in profile
- Request processed within 30 days
- Confirmation sent after deletion
- Backup data deletion within 90 days

**Priority**: P2

**Deletion Process**:
```typescript
// User initiates deletion
POST /api/user/delete-account
{
  "password": "user_password",
  "reason": "optional reason"
}

// System response
{
  "code": 0,
  "message": "Account deletion scheduled. Confirmation email sent."
}
```

#### Scenario: User Deletes Account
**Given** a user requests account deletion
**When** the request is validated
**Then** the deletion should be scheduled and confirmation sent

#### Scenario: Deletion Completed
**Given** the deletion period has passed
**When** checking user data
**Then** all personal data should be removed from active database

---

### COMP-005: Data Export

**Description**: Users must have the right to export their data.

**Acceptance Criteria**:
- Data export option in profile
- Export includes all personal data
- Export format: JSON
- Export available within 24 hours

**Priority**: P2

**Export Content**:
```json
{
  "export_date": "2025-12-28T10:00:00Z",
  "user": {
    "id": 123,
    "name": "...",
    "email": "...",
    "phone": "...",
    "created_at": "..."
  },
  "orders": [...],
  "addresses": [...],
  "coupons": [...]
}
```

#### Scenario: User Exports Data
**Given** a user requests data export
**When** the request is processed
**Then** a download link should be provided within 24 hours

---

## Related Capabilities

- [Security](../security/spec.md): Data handling relates to security requirements
- [Deployment](../deployment/spec.md): Legal pages deployed with application
