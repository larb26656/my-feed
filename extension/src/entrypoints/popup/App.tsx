import { useEffect, useRef, useState } from "react";
import { browser } from "wxt/browser";
import {
	httpTabUrl,
	initialLinkDraft,
	shouldOfferCurrentPage,
} from "../../lib/popup-draft";
import {
	loadExtensionConfig,
	requestSaveLink,
	saveSummary,
} from "../../lib/runtime-client";
import { type FeedConfig, isConfigured } from "../../lib/storage";
import { validateLinkUrl } from "../../lib/url";
import { BrandMark } from "../../ui/BrandMark";
import { StatusBanner, type StatusTone } from "../../ui/StatusBanner";

type Status = { tone: StatusTone; message: string } | null;

export function App() {
	const [config, setConfig] = useState<FeedConfig | null>(null);
	const [tabUrl, setTabUrl] = useState<string | null>(null);
	const [draft, setDraft] = useState("");
	const [saving, setSaving] = useState(false);
	const [status, setStatus] = useState<Status>(null);
	const edited = useRef(false);

	useEffect(() => {
		let active = true;
		void loadExtensionConfig().then((next) => {
			if (active) setConfig(next);
		});
		void browser.tabs
			.query({ active: true, currentWindow: true })
			.then((tabs) => {
				if (!active) return;
				const url = tabs[0]?.url;
				const nextTab = typeof url === "string" ? url : null;
				setTabUrl(nextTab);
				if (!edited.current) setDraft(initialLinkDraft(nextTab));
			})
			.catch(() => {
				if (active) setTabUrl(null);
			});
		return () => {
			active = false;
		};
	}, []);

	const configured = config ? isConfigured(config) : false;
	const link = validateLinkUrl(draft);
	const pageUrl = httpTabUrl(tabUrl);
	const offerCurrentPage = shouldOfferCurrentPage(draft, tabUrl);

	function editDraft(value: string) {
		edited.current = true;
		setDraft(value);
	}

	async function onSubmit(event: { preventDefault(): void }) {
		event.preventDefault();
		if (!link.ok || saving) return;
		setSaving(true);
		setStatus({ tone: "info", message: "Saving…" });
		const result = await requestSaveLink(link.url);
		setSaving(false);
		if (result.ok) {
			setStatus({ tone: "success", message: saveSummary(result) });
			return;
		}
		setStatus({ tone: "error", message: result.message });
	}

	return (
		<main className="popup">
			<header className="header">
				<div className="brand">
					<BrandMark />
					<div>
						<h1>My Feed</h1>
						<p>Save a page or link</p>
					</div>
				</div>
				<button
					type="button"
					className="button secondary"
					onClick={() => {
						void browser.runtime.openOptionsPage();
					}}
				>
					Settings
				</button>
			</header>

			{config !== null && !configured ? (
				<div className="callout">
					<p>Add your My Feed base URL and API key before saving links.</p>
					<button
						type="button"
						className="button"
						onClick={() => {
							void browser.runtime.openOptionsPage();
						}}
					>
						Open settings
					</button>
				</div>
			) : null}

			<form onSubmit={(event) => void onSubmit(event)}>
				<div className="field">
					<label className="field-label" htmlFor="link-url">
						Link to save
					</label>
					<div className="url-field">
						<input
							id="link-url"
							type="url"
							inputMode="url"
							placeholder="https://example.com/post"
							value={draft}
							onChange={(event) => editDraft(event.target.value)}
							autoComplete="off"
							spellCheck={false}
							disabled={saving}
						/>
						{draft.length > 0 ? (
							<button
								type="button"
								className="url-clear"
								aria-label="Clear"
								disabled={saving}
								onClick={() => editDraft("")}
							>
								×
							</button>
						) : null}
					</div>
					{offerCurrentPage && pageUrl ? (
						<button
							type="button"
							className="text-button"
							disabled={saving}
							onClick={() => editDraft(pageUrl)}
						>
							Use current page
						</button>
					) : null}
				</div>
				<button
					type="submit"
					className="button"
					disabled={saving || !configured || !link.ok}
				>
					{saving ? "Saving…" : "Save to My Feed"}
				</button>
			</form>

			{status ? (
				<StatusBanner tone={status.tone} message={status.message} />
			) : null}
		</main>
	);
}
