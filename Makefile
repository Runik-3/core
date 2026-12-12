.PHONY: build
build:
	@wails3 build

.PHONY: package 
package:
	@wails3 package 

.PHONY: flatpak
flatpak: build
	flatpak remote-add --if-not-exists --user flathub https://dl.flathub.org/repo/flathub.flatpakrepo && \
	flatpak-builder --force-clean --user --install-deps-from=flathub --repo=bin/repo bin/build-dir build/linux/flatpak/app.runik.runik.yml && \
	flatpak build-bundle bin/repo bin/runik_linux.flatpak app.runik.runik

.PHONY: dev
dev:
	@wails3 dev

# Used to update build assets when project config data changes.
.PHONY: update-assets
update-assets:
	@wails3 task common:update:build-assets
