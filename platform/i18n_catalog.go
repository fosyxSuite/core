package platform

var catalogs = map[string]map[string]string{
	"en": {
		CodeNotFound:         "Resource not found",
		CodeUnauthorized:     "Authentication required",
		CodeForbidden:        "You do not have permission for this action",
		CodeInvalidJSON:      "Invalid JSON in request body",
		CodeValidationFailed: "Validation failed",
		CodeInvalidID:        "Invalid identifier in path",
		CodePayloadTooLarge:  "Request body is too large",
		CodeInternal:         "Internal server error",
	},
	"nl": {
		CodeNotFound:         "Resource niet gevonden",
		CodeUnauthorized:     "Authenticatie vereist",
		CodeForbidden:        "U heeft geen rechten voor deze actie",
		CodeInvalidJSON:      "Ongeldige JSON in de aanvraag",
		CodeValidationFailed: "Validatie mislukt",
		CodeInvalidID:        "Ongeldige identifier in het pad",
		CodePayloadTooLarge:  "De aanvraag is te groot",
		CodeInternal:         "Interne serverfout",
	},
}
