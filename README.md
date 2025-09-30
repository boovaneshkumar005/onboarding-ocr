
---

# **Employee Onboarding Project**

This Golang project provides a complete workflow for **employee verification** by extracting and validating **Aadhaar, PAN, and bank account details** from uploaded documents using **OCR** and **Eko e-KYC API**.

---

## **Features**

* Upload employee documents: Aadhaar card, PAN card, and bank account proofs.
* Extract text from images using **Tesseract OCR**.
* Automatically extract Aadhaar, PAN, Bank Account, IFSC from the OCR text using **regex patterns**.
* Validate extracted data locally (length, format, checksum).
* Verify authenticity using **Eko e-KYC APIs**.
* Return verification results and risk scoring in **JSON format**.

---

## **How It Works**

### **1. OCR (Optical Character Recognition)**

OCR converts images of documents into **machine-readable text**.

* **Tesseract OCR** is used via the Go package `gosseract/v2`.
* When an employee uploads a document, Tesseract reads the image and outputs **all text content**.
* Example:

```
Aadhaar: 1234 5678 9012
PAN: ABCDE1234F
Bank Account: 123456789012
IFSC: SBIN0001234
```

* The extracted text is then passed to **regex extractors**.

---

### **2. Regex-Based Extraction**

Once OCR provides text, we parse the **specific fields** using **regular expressions**:

| Field    | Regex Pattern               | Example        |
| -------- | --------------------------- | -------------- |
| Aadhaar  | `\b\d{4}\s?\d{4}\s?\d{4}\b` | 1234 5678 9012 |
| PAN      | `\b[A-Z]{5}[0-9]{4}[A-Z]\b` | ABCDE1234F     |
| Bank Acc | `\b\d{9,18}\b`              | 123456789012   |
| IFSC     | `\b[A-Z]{4}0[A-Z0-9]{6}\b`  | SBIN0001234    |

* This step ensures that **only the expected patterns** are extracted.
* Local validation further checks **length, format, and checksums** (e.g., Verhoeff for Aadhaar).

---

### **3. Local Validation**

* **Aadhaar:** 12-digit number with Verhoeff checksum.
* **PAN:** 5 letters + 4 digits + 1 letter.
* **Bank Account & IFSC:** Valid length and IFSC format.

Local validation **filters out obviously invalid numbers** before making API calls.

---

### **4. Eko e-KYC API Integration**

After extracting and validating locally, we verify data using **Eko’s e-KYC API**:

* **Aadhaar verification**: Confirms if the Aadhaar number belongs to the employee.
* **PAN verification**: Confirms if PAN matches employee name.
* **Bank account verification**: Confirms if account number & IFSC belong to the employee.

**Workflow:**

1. User uploads document → OCR → text extraction.
2. Regex extracts specific fields → local validation.
3. Verified fields are sent to **Eko API**.
4. API returns **verified status**.

This ensures **both format-level and official-level verification**, minimizing fraud.

---

### **5. Employee Data Flow**

```
Upload Document
       ↓
   Tesseract OCR
       ↓
Regex Extraction of Aadhaar, PAN, Bank, IFSC
       ↓
Local Validation (format, length, checksum)
       ↓
Eko e-KYC API Verification
       ↓
Final Verified Fields + Risk Score
```

---

## **Technologies Used**

* **Golang** – Backend programming
* **Gin Framework** – REST API server
* **Tesseract OCR (`gosseract/v2`)** – Image-to-text conversion
* **Regex & Verhoeff checksum** – Local validation of fields
* **Eko e-KYC API** – Official verification of Aadhaar, PAN, Bank account
* **JSON responses** – Return verified fields

---

## **Project Structure**

```
employee-onboarding/
├── cmd/server/main.go           # Server entrypoint
├── internal/
│   ├── api/
│   │   ├── upload.go            # File upload & verification handler
│   │   └── extract.go           # Regex extractors
│   ├── ocr/tesseract.go         # OCR extraction
│   ├── kyc/eko_client.go        # Eko API client
│   ├── validation/
│   │   ├── aadhaar.go           # Aadhaar validation
│   │   ├── pan.go               # PAN validation
│   │   └── bank.go              # Bank & IFSC validation
│   └── models/employee.go       # Employee model
├── go.mod
└── go.sum
```

---

## **Setup Instructions (Windows)**

### **1. Install Go**

Download from [https://golang.org/dl/](https://golang.org/dl/) and install.

```powershell
go version
```

---

### **2. Install Tesseract OCR**

1. Download Windows installer from [UB Mannheim](https://github.com/UB-Mannheim/tesseract/wiki)
2. Install (default: `C:\Program Files\Tesseract-OCR`)
3. Add path to **Environment Variables → Path**
4. Verify:

```powershell
tesseract --version
```

---

### **3. Clone Project & Install Dependencies**

```powershell
git clone <repo-url>
cd employee-onboarding
go mod tidy
```

---

### **4. Configure Eko API**

Create **developer key & secret** on [Eko Developer Portal](https://developers.eko.in).

Update in `main.go`:

```go
ekoClient := kyc.NewEkoClient("YOUR_DEV_KEY", "YOUR_SECRET_KEY", "https://staging.eko.in")
```

---

### **5. Run Server**

```powershell
cd cmd/server
go run main.go
```

Server will start on **[http://localhost:8080](http://localhost:8080)**.

---

### **6. API Endpoint**

**POST** `/upload`

Form-data:

* `file` → Employee document image (PNG/JPG/PDF)

**Response JSON Example:**

```json
{
  "Aadhaar": "123456789012",
  "PAN": "ABCDE1234F",
  "BankAccount": "123456789012",
  "IFSC": "SBIN0001234",
  "VerifiedFields": {
    "aadhaar": true,
    "pan": true,
    "bank": true,
    "aadhaar_api": true,
    "pan_api": true,
    "bank_api": true
  },
  "OCRText": {
    "doc": "Extracted OCR text from image..."
  }
}
```

---

### **7. Notes**

* Tesseract **must be installed** and in PATH.
* Eko **staging environment** is used for testing.
* Local validation **prevents unnecessary API calls** for invalid formats.
* Risk scoring can be added to **detect possible fraudulent submissions**.

---
