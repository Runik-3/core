.PHONY: build
build:
	@wails3 build

.PHONY: build-flatpak
build-flatpak:
	flatpak remote-add --if-not-exists --user flathub https://dl.flathub.org/repo/flathub.flatpakrepo && \
	flatpak-builder --force-clean --user --install-deps-from=flathub --repo=build/bin/repo build/bin/build-dir build/linux/app.runik.runik.yml && \
	flatpak build-bundle build/bin/repo build/bin/runik_linux.flatpak app.runik.runik

.PHONY: dev
dev:
	@wails3 dev

# Used to update build assets when project config data changes.
.PHONY: update-assets
update-assets:
	@wails3 task common:update:build-assets
