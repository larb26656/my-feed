.PHONY: help frontend storybook build-storybook hooks generate-api-client check-api-client extension extension-test extension-check extension-typecheck extension-build FORCE

help:
	@echo "make frontend - run React dev server"
	@echo "make storybook - run Storybook dev server"
	@echo "make build-storybook - build Storybook"
	@echo "make hooks    - install Git hooks (requires Lefthook)"
	@echo "make generate-api-client - regenerate FE OpenAPI types from swagger.json"
	@echo "make check-api-client    - fail if FE OpenAPI types drift from swagger.json"
	@echo "make extension - run the browser extension dev server"
	@echo "make extension-test - run extension unit tests"
	@echo "make extension-check - lint and format-check the extension"
	@echo "make extension-typecheck - typecheck the extension"
	@echo "make extension-build - build the Chrome MV3 extension and verify its manifest"
	@echo "Backend commands (run from root with make backend:<target>):"
	@$(MAKE) --no-print-directory -C backend help

backend\:%: FORCE
	$(MAKE) -C backend $*

FORCE:

frontend:
	cd frontend && pnpm run dev

storybook:
	cd frontend && pnpm run storybook

build-storybook:
	cd frontend && pnpm run build-storybook

generate-api-client:
	cd frontend && pnpm openapi:generate

check-api-client:
	cd frontend && pnpm openapi:check

hooks:
	lefthook install

extension:
	cd extension && pnpm run dev

extension-test:
	cd extension && pnpm test

extension-check:
	cd extension && pnpm check .

extension-typecheck:
	cd extension && pnpm typecheck

extension-build:
	cd extension && pnpm build && pnpm verify-manifest
