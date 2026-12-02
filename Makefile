# include ../../app_makefile

.PHONY: api
# generate api proto
api:
	buf generate --template manifest/buf/buf.gen.yaml
	yq -o=json docs/openapi/openapi.yaml > docs/openapi/openapi.json && rm docs/openapi/openapi.yaml
