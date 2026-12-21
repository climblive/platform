WEB_DIR := ../../backend/cmd/api/web

.PHONY: images images-ci web clean test test-ci

web:
	cd .. && pnpm i
	cd .. && pnpm --filter=* build
	rm -rf $(WEB_DIR)/admin $(WEB_DIR)/scoreboard $(WEB_DIR)/scorecard $(WEB_DIR)/www
	cp -r ../admin/dist $(WEB_DIR)/admin
	cp -r ../scoreboard/dist $(WEB_DIR)/scoreboard
	cp -r ../scorecard/dist $(WEB_DIR)/scorecard
	cp -r ../www/dist $(WEB_DIR)/www

images: web
	cd ../../backend && CGO_ENABLED=0 go build -o ./climblive ./cmd/api
	docker build --no-cache ../../backend -t climblive-api:latest

images-ci:
	docker build --no-cache ../../backend -t climblive-api:latest

test: images
	PW_TEST_HTML_REPORT_OPEN='never' pnpm exec playwright test --headed --project="Mobile Chrome"

test-ci: images-ci
	DEBUG=testcontainers* pnpm exec playwright test

clean:
	rm -rf .local
	rm -rf ../../backend/climblive $(WEB_DIR)/admin $(WEB_DIR)/scoreboard $(WEB_DIR)/scorecard $(WEB_DIR)/www
