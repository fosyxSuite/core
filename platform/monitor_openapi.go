package platform

import (
	"log"
	"sync"
)

// monitoringOpenAPI beschrijft de monitoring-paden; MergeOpenAPI voegt ze toe aan openapi.json.
const monitoringOpenAPI = `{
  "paths": {
    "/healthz": {"get": {"summary": "Liveness: het proces leeft", "operationId": "getHealthz", "x-required-role": [],
      "responses": {"200": {"description": "Proces draait", "content": {"application/json": {
        "schema": {"$ref": "#/components/schemas/Health"}, "example": {"status": "ok"}}}}}}},
    "/readyz": {"get": {"summary": "Readiness: Redis en de verplichte onderdelen bereikbaar", "operationId": "getReadyz", "x-required-role": [],
      "responses": {
        "200": {"description": "Alles bereikbaar", "content": {"application/json": {
          "schema": {"$ref": "#/components/schemas/Ready"}, "example": {"status": "ok", "redis": "ok", "bus": "ok"}}}},
        "503": {"description": "Een onderdeel is niet bereikbaar", "content": {"application/json": {
          "schema": {"$ref": "#/components/schemas/Ready"}, "example": {"status": "down", "redis": "down", "bus": "ok"}}}}}}},
    "/metrics": {"get": {"summary": "Prometheus-metrics (tekstformaat)", "operationId": "getMetrics", "x-required-role": [],
      "responses": {"200": {"description": "Metrics", "content": {"text/plain": {
        "schema": {"type": "string"}, "example": "http_requests_total{method=\"GET\",route=\"/healthz\",status=\"200\"} 3\n"}}}}}},
    "/api/v1/status": {"get": {"summary": "Publieke status per onderdeel en versie (voor status.fosyx.com)", "operationId": "getStatus", "x-required-role": [],
      "responses": {"200": {"description": "Statusoverzicht", "content": {"application/json": {
        "schema": {"$ref": "#/components/schemas/Status"},
        "example": {"status": "ok", "version": "0.1.0", "components": {"api": "ok", "redis": "ok", "bus": "ok"}}}}}}}}
  },
  "schemas": {
    "Ready": {"type": "object", "required": ["status"], "properties": {
      "status": {"type": "string", "enum": ["ok", "down"]}, "redis": {"type": "string", "enum": ["ok", "down"]},
      "bus": {"type": "string", "enum": ["ok", "down"]}}},
    "Status": {"type": "object", "required": ["status", "version", "components"], "properties": {
      "status": {"type": "string", "enum": ["ok", "degraded"]}, "version": {"type": "string"},
      "components": {"type": "object", "additionalProperties": {"type": "string", "enum": ["ok", "down"]}}}}
  }
}`

var (
	openAPIOnce   sync.Once
	openAPIMerged []byte
)

// servedOpenAPI geeft het OpenAPI-document inclusief de monitoring-paden (eenmaal samengesteld).
// Mislukt het samenvoegen, dan volgt een logregel en wordt het basisdocument gegeven.
func servedOpenAPI() []byte {
	openAPIOnce.Do(func() {
		merged, err := MergeOpenAPI(openAPIDoc, []byte(monitoringOpenAPI))
		if err != nil {
			log.Printf("waarschuwing: OpenAPI samenvoegen mislukt: %v", err)
			merged = openAPIDoc
		}
		openAPIMerged = merged
	})
	return openAPIMerged
}
