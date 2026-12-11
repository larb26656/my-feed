import { useEffect, useState } from "react";
import { browser } from "wxt/browser";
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
type Pending = "page" | "paste" | null;

export function App() {
	const [config, setConfig] = useState<FeedConfig | null>(null);
	const [tabUrl, setTabUrl] = useState<string | null>(null);
	const [tabReady, setTabReady] = useState(false);
	const [paste, setPaste] = useState("");
	const [pending, setPending] = useState<Pending>(null);
	const [status, setStatus] = useState<Status>(null);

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
				setTabUrl(typeof url === "string" ? url : null);
				setTabReady(true);
			})
			.catch(() => {
				if (active) setTabReady(true);
			});
		return () => {
			active = false;
		};
	}, []);

	const configured = config ? isConfigured(config) : false;
	const page = tabUrl ? validateLinkUrl(tabUrl) : null;
	const loadingConfig = config === null;

	async function save(url: string, action: Exclude<Pending, null>) {
		setPending(action);
		setStatus({ tone: "info", message: "Saving…" });
		const result = await requestSaveLink(url);
		setPending(null);
		if (result.ok) {
			setStatus({ tone: "success", message: saveSummary(result) });
			if (action === "paste") setPaste("");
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

			{!loadingConfig && !configured ? (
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

			<section className="section" aria-labelledby="current-page-heading">
				<h2 id="current-page-heading">Current page</h2>
				{!tabReady ? (
					<p className="hint">Looking up this tab…</p>
				) : page?.ok ? (
					<p className="url-preview">{page.url}</p>
				) : (
					<p className="hint">Open an http or https page to save it.</p>
				)}
				<button
					type="button"
					className="button"
					disabled={pending !== null || !configured || !page?.ok}
					onClick={() => {
						if (page?.ok) void save(page.url, "page");
					}}
				>
					{pending === "page" ? "Saving…" : "Save current page"}
				</button>
			</section>

			<form
				className="section"
				onSubmit={(event) => {
					event.preventDefault();
					const link = validateLinkUrl(paste);
					if (!link.ok) {
						setStatus({ tone: "error", message: link.message });
						return;
					}
					void save(link.url, "paste");
				}}
			>
				<label className="field" htmlFor="paste-url">
					<span className="field-label">Paste a URL</span>
					<input
						id="paste-url"
						type="url"
						inputMode="url"
						placeholder="https://example.com/post"
						value={paste}
						onChange={(event) => setPaste(event.target.value)}
						autoComplete="off"
						spellCheck={false}
					/>
				</label>
				<button
					type="submit"
					className="button"
					disabled={pending !== null || !configured || paste.trim() === ""}
				>
					{pending === "paste" ? "Saving…" : "Save URL"}
				</button>
			</form>

			{status ? (
				<StatusBanner tone={status.tone} message={status.message} />
			) : null}
		</main>
	);
}
