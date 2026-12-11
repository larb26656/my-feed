import { browser } from "wxt/browser";
import {
	type HandlerDeps,
	handleContextMenuClick,
	handleRuntimeMessage,
	type Notice,
	registerSaveContextMenu,
} from "../lib/background-handlers";

const badgeMs = 2500;

export default defineBackground(() => {
	const deps: HandlerDeps = {
		storage: {
			get: (keys) =>
				browser.storage.local.get(keys) as Promise<Record<string, unknown>>,
			set: (items) => browser.storage.local.set(items),
		},
		permissions: {
			contains: (query) => browser.permissions.contains(query),
		},
		fetch: globalThis.fetch.bind(globalThis),
		notify: showNotice,
	};

	const register = () => {
		void registerSaveContextMenu(browser.contextMenus).catch(
			(error: unknown) => {
				console.error("Failed to register Save to My Feed menu", error);
			},
		);
	};
	browser.runtime.onInstalled.addListener(register);
	browser.runtime.onStartup.addListener(register);
	register();

	browser.contextMenus.onClicked.addListener((info, tab) => {
		void handleContextMenuClick(
			{
				menuItemId: info.menuItemId,
				linkUrl: info.linkUrl,
				pageUrl: info.pageUrl,
			},
			tab?.url ? { url: tab.url } : undefined,
			deps,
		);
	});

	browser.runtime.onMessage.addListener((message, _sender, sendResponse) => {
		void handleRuntimeMessage(message, deps)
			.then((result) => {
				sendResponse(result);
			})
			.catch((error: unknown) => {
				sendResponse({
					ok: false,
					code: "unknown",
					message:
						error instanceof Error ? error.message : "Something went wrong.",
				});
			});
		return true;
	});
});

async function showNotice(notice: Notice): Promise<void> {
	try {
		await browser.notifications.create({
			type: "basic",
			iconUrl: browser.runtime.getURL("/icon-128.png"),
			title: notice.title,
			message: notice.message,
		});
	} catch (error) {
		console.error("Could not show a My Feed notification", error);
	}

	const color = notice.tone === "success" ? "#16a34a" : "#dc2626";
	const text = notice.tone === "success" ? "OK" : "!";
	try {
		await browser.action.setBadgeBackgroundColor({ color });
		await browser.action.setBadgeText({ text });
		setTimeout(() => {
			void browser.action.setBadgeText({ text: "" });
		}, badgeMs);
	} catch (error) {
		console.error("Could not update the My Feed badge", error);
	}
}
