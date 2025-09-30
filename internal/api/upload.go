package api

import (
	"employee-onboarding/internal/kyc"
	"employee-onboarding/internal/models"
	"employee-onboarding/internal/ocr"
	"employee-onboarding/internal/validation"
	"net/http"

	"github.com/gin-gonic/gin"
)

func UploadEmployeeDoc(c *gin.Context, ekoClient *kyc.EkoClient) {
	file, _ := c.FormFile("file")
	c.SaveUploadedFile(file, file.Filename)

	text := ocr.ExtractText(file.Filename)

	emp := &models.Employee{
		OCRText:        map[string]string{"doc": text},
		VerifiedFields: make(map[string]bool),
	}

	// Regex extraction
	emp.Aadhaar = extractAadhaar(text)
	emp.PAN = extractPAN(text)
	emp.BankAccount = extractBankAccount(text)
	emp.IFSC = extractIFSC(text)

	// Local validation
	emp.VerifiedFields["aadhaar"] = validation.ValidateAadhaar(emp.Aadhaar)
	emp.VerifiedFields["pan"] = validation.ValidatePAN(emp.PAN)
	emp.VerifiedFields["bank"] = validation.ValidateBankAccount(emp.BankAccount, emp.IFSC)

	// Real verification via Eko APIs
	aadhaarResp, _ := ekoClient.VerifyAadhaar(emp.Aadhaar, emp.Name, emp.DOB, "OTP", "OTP_REF_ID")
	panResp, _ := ekoClient.VerifyPAN(emp.PAN, emp.Name)
	bankResp, _ := ekoClient.VerifyBank(emp.BankAccount, emp.IFSC, emp.Name)

	emp.VerifiedFields["aadhaar_api"] = aadhaarResp["status"] == "verified"
	emp.VerifiedFields["pan_api"] = panResp["status"] == "verified"
	emp.VerifiedFields["bank_api"] = bankResp["status"] == "verified"

	c.JSON(http.StatusOK, emp)
}
